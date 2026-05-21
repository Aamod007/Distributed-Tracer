package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	"github.com/anomalyco/distributed-tracer/pkg/telemetry"
	orderv1 "github.com/anomalyco/distributed-tracer/proto/order"
	paymentv1 "github.com/anomalyco/distributed-tracer/proto/payment"
)

type server struct {
	orderv1.UnimplementedOrderServiceServer
	mu             sync.RWMutex
	orders         map[string]*orderv1.Order
	paymentClient  paymentv1.PaymentServiceClient
	paymentConn    *grpc.ClientConn
}

func newServer(paymentAddr string) (*server, error) {
	conn, err := grpc.NewClient(paymentAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		telemetry.WithDialOption(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to payment service: %w", err)
	}

	return &server{
		orders:        make(map[string]*orderv1.Order),
		paymentClient: paymentv1.NewPaymentServiceClient(conn),
		paymentConn:   conn,
	}, nil
}

func (s *server) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.CreateOrderResponse, error) {
	tracer := otel.Tracer("order-service")
	ctx, span := tracer.Start(ctx, "OrderService.CreateOrder")
	defer span.End()

	userID := telemetry.GetUserIDFromBaggage(ctx)
	if userID == "" {
		userID = req.GetUserId()
	}

	span.SetAttributes(
		attribute.String("user_id", userID),
		attribute.String("item", req.GetItem()),
		attribute.Float64("amount", req.GetAmount()),
	)

	orderID := fmt.Sprintf("ord_%d", rand.Intn(100000))

	span.AddEvent("order_created", trace.WithAttributes(
		attribute.String("order_id", orderID),
		attribute.String("user_id", userID),
	))

	span.AddEvent("payment_processing")

	paymentCtx := metadata.NewOutgoingContext(ctx, metadata.New(nil))
	paymentCtx = telemetry.WithUserIDBaggage(paymentCtx, userID)

	chaosMD := getChaosMetadata(ctx)
	if len(chaosMD) > 0 {
		paymentCtx = metadata.NewOutgoingContext(paymentCtx, chaosMD)
	}

	chargeResp, err := s.paymentClient.Charge(paymentCtx, &paymentv1.ChargeRequest{
		OrderId: orderID,
		UserId:  userID,
		Amount:  req.GetAmount(),
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "payment failed")
		span.SetAttributes(attribute.Bool("error", true))

		s.mu.Lock()
		s.orders[orderID] = &orderv1.Order{
			OrderId: orderID,
			UserId:  userID,
			Item:    req.GetItem(),
			Amount:  req.GetAmount(),
			Status:  "payment_failed",
		}
		s.mu.Unlock()

		return &orderv1.CreateOrderResponse{
			OrderId: orderID,
			Status:  "payment_failed",
		}, nil
	}

	span.AddEvent("payment_completed", trace.WithAttributes(attribute.String("transaction_id", chargeResp.GetTransactionId())))

	s.mu.Lock()
	s.orders[orderID] = &orderv1.Order{
		OrderId: orderID,
		UserId:  userID,
		Item:    req.GetItem(),
		Amount:  req.GetAmount(),
		Status:  "created",
	}
	s.mu.Unlock()

	span.SetAttributes(attribute.String("order_id", orderID))

	return &orderv1.CreateOrderResponse{
		OrderId: orderID,
		Status:  "created",
	}, nil
}

func (s *server) GetOrder(ctx context.Context, req *orderv1.GetOrderRequest) (*orderv1.GetOrderResponse, error) {
	tracer := otel.Tracer("order-service")
	ctx, span := tracer.Start(ctx, "OrderService.GetOrder")
	defer span.End()

	span.SetAttributes(attribute.String("order_id", req.GetOrderId()))

	s.mu.RLock()
	order, ok := s.orders[req.GetOrderId()]
	s.mu.RUnlock()

	if !ok {
		err := fmt.Errorf("order %s not found", req.GetOrderId())
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		span.SetAttributes(attribute.Bool("error", true))
		return nil, err
	}

	span.AddEvent("order_retrieved")

	return &orderv1.GetOrderResponse{
		OrderId: order.OrderId,
		UserId:  order.UserId,
		Item:    order.Item,
		Amount:  order.Amount,
		Status:  order.Status,
	}, nil
}

func (s *server) ListOrders(ctx context.Context, req *orderv1.ListOrdersRequest) (*orderv1.ListOrdersResponse, error) {
	tracer := otel.Tracer("order-service")
	ctx, span := tracer.Start(ctx, "OrderService.ListOrders")
	defer span.End()

	span.SetAttributes(attribute.String("user_id", req.GetUserId()))

	s.mu.RLock()
	defer s.mu.RUnlock()

	var orders []*orderv1.Order
	for _, o := range s.orders {
		if req.GetUserId() == "" || o.UserId == req.GetUserId() {
			orders = append(orders, o)
			if int32(len(orders)) >= req.GetLimit() && req.GetLimit() > 0 {
				break
			}
		}
	}

	span.AddEvent("orders_listed", trace.WithAttributes(attribute.Int("count", len(orders))))

	return &orderv1.ListOrdersResponse{Orders: orders}, nil
}

func getChaosMetadata(ctx context.Context) metadata.MD {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return nil
	}
	result := metadata.MD{}
	if vals := md.Get("chaos-type"); len(vals) > 0 {
		result.Set("chaos-type", vals[0])
	}
	if vals := md.Get("chaos-value"); len(vals) > 0 {
		result.Set("chaos-value", vals[0])
	}
	if vals := md.Get("chaos-duration"); len(vals) > 0 {
		result.Set("chaos-duration", vals[0])
	}
	if vals := md.Get("payment-chaos-type"); len(vals) > 0 {
		result.Set("chaos-type", vals[0])
	}
	if vals := md.Get("payment-chaos-value"); len(vals) > 0 {
		result.Set("chaos-value", vals[0])
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

func main() {
	ctx := context.Background()
	collectorAddr := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if collectorAddr == "" {
		collectorAddr = "otel-collector:4317"
	}

	tp, err := telemetry.NewTracerProvider(ctx, "order-service", collectorAddr)
	if err != nil {
		log.Fatalf("Failed to create tracer provider: %v", err)
	}
	defer telemetry.ShutdownTracerProvider(ctx, tp)

	port := os.Getenv("PORT")
	if port == "" {
		port = "9002"
	}

	paymentAddr := os.Getenv("PAYMENT_SERVICE_ADDR")
	if paymentAddr == "" {
		paymentAddr = "payment:9003"
	}

	srv, err := newServer(paymentAddr)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}
	defer srv.paymentConn.Close()

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer(telemetry.WithStatsHandler())
	orderv1.RegisterOrderServiceServer(s, srv)

	log.Printf("Order service listening on :%s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
