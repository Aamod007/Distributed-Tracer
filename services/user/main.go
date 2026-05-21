package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"

	"google.golang.org/grpc"

	"github.com/anomalyco/distributed-tracer/pkg/telemetry"
	userv1 "github.com/anomalyco/distributed-tracer/proto/user"
)

type server struct {
	userv1.UnimplementedUserServiceServer
	users map[string]*userv1.GetUserResponse
}

func newServer() *server {
	return &server{
		users: map[string]*userv1.GetUserResponse{
			"u1": {UserId: "u1", Name: "Alice", Email: "alice@example.com"},
			"u2": {UserId: "u2", Name: "Bob", Email: "bob@example.com"},
			"u3": {UserId: "u3", Name: "Charlie", Email: "charlie@example.com"},
		},
	}
}

func (s *server) GetUser(ctx context.Context, req *userv1.GetUserRequest) (*userv1.GetUserResponse, error) {
	user, ok := s.users[req.GetUserId()]
	if !ok {
		return nil, fmt.Errorf("user %s not found", req.GetUserId())
	}
	return user, nil
}

func (s *server) ValidateToken(ctx context.Context, req *userv1.ValidateTokenRequest) (*userv1.ValidateTokenResponse, error) {
	if req.GetToken() == "" {
		return &userv1.ValidateTokenResponse{Valid: false}, nil
	}
	return &userv1.ValidateTokenResponse{Valid: true, UserId: "u1"}, nil
}

func main() {
	ctx := context.Background()
	collectorAddr := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if collectorAddr == "" {
		collectorAddr = "otel-collector:4317"
	}

	tp, err := telemetry.NewTracerProvider(ctx, "user-service", collectorAddr)
	if err != nil {
		log.Fatalf("Failed to create tracer provider: %v", err)
	}
	defer telemetry.ShutdownTracerProvider(ctx, tp)

	port := os.Getenv("PORT")
	if port == "" {
		port = "9001"
	}

	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("Failed to listen: %v", err)
	}

	s := grpc.NewServer(telemetry.WithStatsHandler())
	userv1.RegisterUserServiceServer(s, newServer())

	log.Printf("User service listening on :%s", port)
	if err := s.Serve(lis); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
