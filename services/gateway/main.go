package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"

	"github.com/anomalyco/distributed-tracer/pkg/telemetry"
	orderv1 "github.com/anomalyco/distributed-tracer/proto/order"
	userv1 "github.com/anomalyco/distributed-tracer/proto/user"
)

type ChaosRequest struct {
	Service  string  `json:"service"`
	Type     string  `json:"type"`
	Value    float64 `json:"value"`
	Duration int     `json:"duration"`
}

type ChaosState struct {
	mu        sync.RWMutex
	active    map[string]*ChaosRequest
	expiresAt map[string]time.Time
}

func NewChaosState() *ChaosState {
	return &ChaosState{
		active:    make(map[string]*ChaosRequest),
		expiresAt: make(map[string]time.Time),
	}
}

func (cs *ChaosState) Set(req *ChaosRequest) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.active[req.Service] = req
	cs.expiresAt[req.Service] = time.Now().Add(time.Duration(req.Duration) * time.Second)
}

func (cs *ChaosState) Get(service string) *ChaosRequest {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	if expires, ok := cs.expiresAt[service]; ok && time.Now().After(expires) {
		return nil
	}
	return cs.active[service]
}

func (cs *ChaosState) GetAll() map[string]*ChaosRequest {
	cs.mu.RLock()
	defer cs.mu.RUnlock()
	result := make(map[string]*ChaosRequest)
	for svc, req := range cs.active {
		if expires, ok := cs.expiresAt[svc]; ok && time.Now().Before(expires) {
			result[svc] = req
		}
	}
	return result
}

func (cs *ChaosState) Clear(service string) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	delete(cs.active, service)
	delete(cs.expiresAt, service)
}

type gatewayHandler struct {
	userClient    userv1.UserServiceClient
	orderClient   orderv1.OrderServiceClient
	chaosState    *ChaosState
	userConn      *grpc.ClientConn
	orderConn     *grpc.ClientConn
}

func newGatewayHandler(userAddr, orderAddr string) (*gatewayHandler, error) {
	userConn, err := grpc.NewClient(userAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		telemetry.WithDialOption(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to user service: %w", err)
	}

	orderConn, err := grpc.NewClient(orderAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		telemetry.WithDialOption(),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to order service: %w", err)
	}

	return &gatewayHandler{
		userClient:  userv1.NewUserServiceClient(userConn),
		orderClient: orderv1.NewOrderServiceClient(orderConn),
		chaosState:  NewChaosState(),
		userConn:    userConn,
		orderConn:   orderConn,
	}, nil
}

func (h *gatewayHandler) createOrder(w http.ResponseWriter, r *http.Request) {
	ctx, span := otel.Tracer("gateway").Start(r.Context(), "Gateway.CreateOrder")
	defer span.End()

	var req struct {
		UserID string  `json:"user_id"`
		Item   string  `json:"item"`
		Amount float64 `json:"amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid request")
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if req.UserID == "" {
		req.UserID = "u1"
	}

	ctx = telemetry.WithUserIDBaggage(ctx, req.UserID)

	span.SetAttributes(
		attribute.String("user_id", req.UserID),
		attribute.String("item", req.Item),
		attribute.Float64("amount", req.Amount),
	)

	userCtx := ctx
	if chaos := h.chaosState.Get("user"); chaos != nil {
		md := metadata.New(map[string]string{
			"chaos-type":  chaos.Type,
			"chaos-value": fmt.Sprintf("%f", chaos.Value),
		})
		userCtx = metadata.NewOutgoingContext(userCtx, md)
	}

	_, err := h.userClient.GetUser(userCtx, &userv1.GetUserRequest{UserId: req.UserID})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "user lookup failed")
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}

	span.AddEvent("user_validated")

	orderCtx := ctx
	chaosMD := metadata.MD{}
	if chaos := h.chaosState.Get("order"); chaos != nil {
		chaosMD.Set("chaos-type", chaos.Type)
		chaosMD.Set("chaos-value", fmt.Sprintf("%f", chaos.Value))
	}
	if chaos := h.chaosState.Get("payment"); chaos != nil {
		chaosMD.Set("payment-chaos-type", chaos.Type)
		chaosMD.Set("payment-chaos-value", fmt.Sprintf("%f", chaos.Value))
	}
	if len(chaosMD) > 0 {
		orderCtx = metadata.NewOutgoingContext(orderCtx, chaosMD)
	}

	orderResp, err := h.orderClient.CreateOrder(orderCtx, &orderv1.CreateOrderRequest{
		UserId: req.UserID,
		Item:   req.Item,
		Amount: req.Amount,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "order creation failed")
		http.Error(w, "order creation failed", http.StatusInternalServerError)
		return
	}

	span.AddEvent("order_created", trace.WithAttributes(attribute.String("order_id", orderResp.GetOrderId())))

	traceID := ""
	if spanCtx := span.SpanContext(); spanCtx.HasTraceID() {
		traceID = spanCtx.TraceID().String()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"order_id": orderResp.GetOrderId(),
		"trace_id": traceID,
		"status":   orderResp.GetStatus(),
	})
}

func (h *gatewayHandler) getOrder(w http.ResponseWriter, r *http.Request) {
	ctx, span := otel.Tracer("gateway").Start(r.Context(), "Gateway.GetOrder")
	defer span.End()

	orderID := strings.TrimPrefix(r.URL.Path, "/orders/")
	if orderID == "" {
		http.Error(w, "order ID required", http.StatusBadRequest)
		return
	}

	span.SetAttributes(attribute.String("order_id", orderID))

	orderCtx := ctx
	if chaos := h.chaosState.Get("order"); chaos != nil {
		md := metadata.New(map[string]string{
			"chaos-type":  chaos.Type,
			"chaos-value": fmt.Sprintf("%f", chaos.Value),
		})
		orderCtx = metadata.NewOutgoingContext(orderCtx, md)
	}

	resp, err := h.orderClient.GetOrder(orderCtx, &orderv1.GetOrderRequest{OrderId: orderID})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "order not found")
		http.Error(w, "order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *gatewayHandler) handleChaos(w http.ResponseWriter, r *http.Request) {
	_, span := otel.Tracer("gateway").Start(r.Context(), "Gateway.Chaos")
	defer span.End()

	var req ChaosRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "invalid chaos request")
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}

	if req.Service == "" || req.Type == "" || req.Value == 0 || req.Duration == 0 {
		http.Error(w, "service, type, value, and duration are required", http.StatusBadRequest)
		return
	}

	span.SetAttributes(
		attribute.String("chaos_service", req.Service),
		attribute.String("chaos_type", req.Type),
		attribute.Float64("chaos_value", req.Value),
		attribute.Int("chaos_duration", req.Duration),
	)

	h.chaosState.Set(&req)

	span.AddEvent("chaos_injected")

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":   "chaos injected",
		"service":  req.Service,
		"type":     req.Type,
		"value":    req.Value,
		"duration": req.Duration,
	})
}

func (h *gatewayHandler) handleChaosStatus(w http.ResponseWriter, r *http.Request) {
	_, span := otel.Tracer("gateway").Start(r.Context(), "Gateway.ChaosStatus")
	defer span.End()

	chaos := h.chaosState.GetAll()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"active_chaos": chaos,
	})
}

func (h *gatewayHandler) handleMetrics(w http.ResponseWriter, r *http.Request) {
	_, span := otel.Tracer("gateway").Start(r.Context(), "Gateway.Metrics")
	defer span.End()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"services": []map[string]interface{}{
			{"name": "gateway", "port": 8080, "status": "healthy"},
			{"name": "user", "port": 9001, "status": "healthy"},
			{"name": "order", "port": 9002, "status": "healthy"},
			{"name": "payment", "port": 9003, "status": "healthy"},
		},
		"dependencies": []map[string]interface{}{
			{"source": "gateway", "target": "user", "type": "gRPC"},
			{"source": "gateway", "target": "order", "type": "gRPC"},
			{"source": "order", "target": "payment", "type": "gRPC"},
		},
		"timestamp": time.Now().Unix(),
	})
}

func (h *gatewayHandler) handleTraces(w http.ResponseWriter, r *http.Request) {
	_, span := otel.Tracer("gateway").Start(r.Context(), "Gateway.Traces")
	defer span.End()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"traces": []map[string]interface{}{},
		"note":   "Traces are available in Jaeger UI at http://localhost:16686",
	})
}

func main() {
	ctx := context.Background()
	collectorAddr := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if collectorAddr == "" {
		collectorAddr = "otel-collector:4317"
	}

	tp, err := telemetry.NewTracerProvider(ctx, "gateway-service", collectorAddr)
	if err != nil {
		log.Fatalf("Failed to create tracer provider: %v", err)
	}
	defer telemetry.ShutdownTracerProvider(ctx, tp)

	userAddr := os.Getenv("USER_SERVICE_ADDR")
	if userAddr == "" {
		userAddr = "user:9001"
	}

	orderAddr := os.Getenv("ORDER_SERVICE_ADDR")
	if orderAddr == "" {
		orderAddr = "order:9002"
	}

	handler, err := newGatewayHandler(userAddr, orderAddr)
	if err != nil {
		log.Fatalf("Failed to create gateway handler: %v", err)
	}
	defer handler.userConn.Close()
	defer handler.orderConn.Close()

	mux := http.NewServeMux()

	mux.Handle("POST /orders", otelhttp.NewHandler(http.HandlerFunc(handler.createOrder), "CreateOrder"))
	mux.Handle("GET /orders/{id}", otelhttp.NewHandler(http.HandlerFunc(handler.getOrder), "GetOrder"))
	mux.Handle("POST /chaos", otelhttp.NewHandler(http.HandlerFunc(handler.handleChaos), "Chaos"))
	mux.Handle("GET /api/chaos", otelhttp.NewHandler(http.HandlerFunc(handler.handleChaosStatus), "ChaosStatus"))
	mux.Handle("GET /api/metrics", otelhttp.NewHandler(http.HandlerFunc(handler.handleMetrics), "Metrics"))
	mux.Handle("GET /api/traces", otelhttp.NewHandler(http.HandlerFunc(handler.handleTraces), "Traces"))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Gateway service listening on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
