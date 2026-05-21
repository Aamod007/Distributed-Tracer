package telemetry

import (
	"context"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel/baggage"
	"google.golang.org/grpc"
	"google.golang.org/grpc/stats"
)

func ServerStatsHandler() stats.Handler {
	return otelgrpc.NewServerHandler()
}

func ClientStatsHandler() stats.Handler {
	return otelgrpc.NewClientHandler()
}

func WithStatsHandler() grpc.ServerOption {
	return grpc.StatsHandler(ServerStatsHandler())
}

func WithDialOption() grpc.DialOption {
	return grpc.WithStatsHandler(ClientStatsHandler())
}

func WithUserIDBaggage(ctx context.Context, userID string) context.Context {
	m, err := baggage.NewMember("user_id", userID)
	if err != nil {
		return ctx
	}
	b, err := baggage.New(m)
	if err != nil {
		return ctx
	}
	return baggage.ContextWithBaggage(ctx, b)
}

func GetUserIDFromBaggage(ctx context.Context) string {
	b := baggage.FromContext(ctx)
	for _, m := range b.Members() {
		if m.Key() == "user_id" {
			return m.Value()
		}
	}
	return ""
}
