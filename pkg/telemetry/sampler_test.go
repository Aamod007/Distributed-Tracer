package telemetry

import (
	"testing"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func TestErrorAlwaysSampler_ErrorSpan(t *testing.T) {
	base := sdktrace.TraceIDRatioBased(0.0)
	sampler := NewErrorAlwaysSampler(base)

	params := sdktrace.SamplingParameters{
		Attributes: []attribute.KeyValue{
			attribute.Bool("error", true),
		},
	}

	result := sampler.ShouldSample(params)

	if result.Decision != sdktrace.RecordAndSample {
		t.Errorf("Expected RecordAndSample for error span, got %v", result.Decision)
	}
}

func TestErrorAlwaysSampler_NormalSpan(t *testing.T) {
	base := sdktrace.TraceIDRatioBased(0.0)
	sampler := NewErrorAlwaysSampler(base)

	params := sdktrace.SamplingParameters{
		Attributes: []attribute.KeyValue{
			attribute.String("key", "value"),
		},
	}

	result := sampler.ShouldSample(params)

	if result.Decision == sdktrace.RecordAndSample {
		t.Errorf("Expected Drop for normal span with 0%% base rate, got %v", result.Decision)
	}
}

func TestErrorAlwaysSampler_Description(t *testing.T) {
	base := sdktrace.TraceIDRatioBased(0.1)
	sampler := NewErrorAlwaysSampler(base)

	desc := sampler.Description()

	if desc == "" {
		t.Error("Expected non-empty description")
	}
}

func BenchmarkErrorAlwaysSampler(b *testing.B) {
	base := sdktrace.TraceIDRatioBased(0.1)
	sampler := NewErrorAlwaysSampler(base)

	params := sdktrace.SamplingParameters{
		Attributes: []attribute.KeyValue{
			attribute.Bool("error", true),
		},
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		sampler.ShouldSample(params)
	}
}
