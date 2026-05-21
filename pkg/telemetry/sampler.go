package telemetry

import (
	"fmt"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

type ErrorAlwaysSampler struct {
	base sdktrace.Sampler
}

func NewErrorAlwaysSampler(base sdktrace.Sampler) ErrorAlwaysSampler {
	return ErrorAlwaysSampler{base: base}
}

func (s ErrorAlwaysSampler) ShouldSample(p sdktrace.SamplingParameters) sdktrace.SamplingResult {
	for _, attr := range p.Attributes {
		if attr.Key == "error" && attr.Value.AsBool() {
			return sdktrace.SamplingResult{Decision: sdktrace.RecordAndSample}
		}
		if attr.Key == attribute.Key("exception.message") {
			return sdktrace.SamplingResult{Decision: sdktrace.RecordAndSample}
		}
	}

	result := s.base.ShouldSample(p)
	return result
}

func (s ErrorAlwaysSampler) Description() string {
	return fmt.Sprintf("ErrorAlways{base=%s}", s.base.Description())
}
