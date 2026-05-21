package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net"
	"os"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/anomalyco/distributed-tracer/pkg/telemetry"
	paymentv1 "github.com/anomalyco/distributed-tracer/proto/payment"
)

type server struct {
	paymentv1.UnimplementedPaymentServiceServer
	transactions map[string]*paymentv1.ChargeResponse
}

func newServer() *server {
	return &server{
		transactions: make(map[string]*paymentv1.ChargeResponse),
	}
}

func getChaosFromMetadata(ctx context.Context) (string, float64) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", 0
	}
	if vals := md.Get("chaos-type"); len(vals) > 0 {
		chaosType := vals[0]
		if vals := md.Get("chaos-value"); len(vals) > 0 {
			var v float64
			fmt.Sscanf(vals[0], "%f", &v)
			return chaosType, v
		}
	}
	return "", 0
}

func (s *server) Charge(ctx context.Context, req *paymentv1.ChargeRequest) (*paymentv1.ChargeResponse, error) {
	tracer := otel.Tracer("payment-service")
	ctx, span := tracer.Start(ctx, "PaymentService.Charge")
	defer span.End()

	span.SetAttributes(
		attribute.String("order_id", req.GetOrderId()),
		attribute.String("user_id", req.GetUserId()),
		attribute.Float64("amount", req.GetAmount()),
	)

	span.AddEvent("payment_initiated")

	chaosType, chaosValue := getChaosFromMetadata(ctx)

	if chaosType == "latency" && chaosValue > 0 {
		span.AddEvent("chaos_latency_injected", trace.WithAttributes(attribute.Int64("latency_ms", int64(chaosValue))))
		time.Sleep(time.Duration(chaosValue) * time.Millisecond)
	}

	baseErrorRate := 0.02
	if val := os.Getenv("BASE_ERROR_RATE"); val != "" {
		fmt.Sscanf(val, "%f", &baseErrorRate)
	}

	errorRate := baseErrorRate
	if chaosType == "error_rate" && chaosValue > 0 {
		errorRate = chaosValue
	}

	if rand.Float64() < errorRate {
		err := fmt.Errorf("payment processing failed: simulated error")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		span.SetAttributes(attribute.Bool("error", true))
		span.AddEvent("payment_failed")
		return nil, err
	}

	txID := fmt.Sprintf("tx_%d", time.Now().UnixNano())
	s.transactions[txID] = &paymentv1.ChargeResponse{
		TransactionId: txID,
		Status:        "completed",
	}

	span.AddEvent("payment_completed", trace.WithAttributes(attribute.String("transaction_id", txID)))
	span.SetAttributes(attribute.String("transaction_id", txID))

	return &paymentv1.ChargeResponse{
		TransactionId: txID,
		Status:        "completed",
	}, nil
}

func (s *server) Refund(ctx context.Context, req *paymentv1.RefundRequest) (*paymentv1.RefundResponse, error) {
	tracer := otel.Tracer("payment-service")
	ctx, span := tracer.Start(ctx, "PaymentService.Refund")
	defer span.End()

	span.SetAttributes(
		attribute.String("transaction_id", req.GetTransactionId()),
		attribute.Float64("amount", req.GetAmount()),
	)

	span.AddEvent("refund_initiated")

	if _, ok := s.transactions[req.GetTransactionId()]; !ok {
		err := fmt.Errorf("transaction %s not found", req.GetTransactionId())
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		span.SetAttributes(attribute.Bool("error", true))
		return nil, err
	}

	refundID := fmt.Sprintf("rf_%d", time.Now().UnixNano())
	span.AddEvent("refund_completed", trace.WithAttributes(attribute.String("refund_id", refundID)))

	return &paymentv1.RefundResponse{
		Status:   "refunded",
		RefundId: refundID,
	}, nil
}

func main() {
	ctx := context.Background()
	collectorAddr := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if collectorAddr == "" {
		collectorAddr = "otel-collector:4317"
	}

	tp, err := telemetry.NewTracerProvider(ctx, "payment-service", collectorAddr)
	if err != nil {
		log.Fatalf("Failed to create tracer provider: %v", err)
	}
	defer telemetry.ShutdownTracerProvider(ctx, tp)

	port := os.Getenv("PORT")
	if port == "" {
		port = "9003"
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer(telemetry.WithStatsHandler())
	paymentv1.RegisterPaymentServiceServer(s, newServer())

	log.Printf("Payment service listening on :%s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
