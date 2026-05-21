package chaos

import (
	"testing"
	"time"
)

func TestNewState(t *testing.T) {
	s := NewState()
	if s == nil {
		t.Fatal("Expected non-nil state")
	}
	if len(s.configs) != 0 {
		t.Error("Expected empty configs")
	}
}

func TestSetAndGet(t *testing.T) {
	s := NewState()
	cfg := &Config{
		Type:     "latency",
		Value:    2000,
		Duration: 30,
	}

	s.Set("payment", cfg)

	result := s.Get("payment")
	if result == nil {
		t.Fatal("Expected non-nil config")
	}
	if result.Type != "latency" {
		t.Errorf("Expected type 'latency', got '%s'", result.Type)
	}
	if result.Value != 2000 {
		t.Errorf("Expected value 2000, got %f", result.Value)
	}
}

func TestGetNonExistent(t *testing.T) {
	s := NewState()
	result := s.Get("nonexistent")
	if result != nil {
		t.Error("Expected nil for non-existent service")
	}
}

func TestClear(t *testing.T) {
	s := NewState()
	cfg := &Config{Type: "latency", Value: 1000, Duration: 30}
	s.Set("payment", cfg)

	s.Clear("payment")

	result := s.Get("payment")
	if result != nil {
		t.Error("Expected nil after clear")
	}
}

func TestGetAll(t *testing.T) {
	s := NewState()
	s.Set("payment", &Config{Type: "latency", Value: 2000, Duration: 30})
	s.Set("order", &Config{Type: "error_rate", Value: 0.5, Duration: 60})

	all := s.GetAll()
	if len(all) != 2 {
		t.Errorf("Expected 2 active configs, got %d", len(all))
	}
}

func TestApplyLatency(t *testing.T) {
	s := NewState()
	s.Set("payment", &Config{Type: "latency", Value: 2000, Duration: 30})

	latency := s.ApplyLatency("payment")
	if latency != 2*time.Second {
		t.Errorf("Expected 2s latency, got %v", latency)
	}

	noLatency := s.ApplyLatency("user")
	if noLatency != 0 {
		t.Errorf("Expected 0 latency for non-configured service, got %v", noLatency)
	}
}

func TestGetErrorRate(t *testing.T) {
	s := NewState()
	s.Set("payment", &Config{Type: "error_rate", Value: 0.5, Duration: 30})

	rate := s.GetErrorRate("payment")
	if rate != 0.5 {
		t.Errorf("Expected 0.5 error rate, got %f", rate)
	}

	noRate := s.GetErrorRate("user")
	if noRate != 0 {
		t.Errorf("Expected 0 error rate for non-configured service, got %f", noRate)
	}
}

func TestExpiry(t *testing.T) {
	s := NewState()
	s.Set("payment", &Config{Type: "latency", Value: 1000, Duration: 0})

	time.Sleep(100 * time.Millisecond)

	result := s.Get("payment")
	if result != nil {
		t.Error("Expected nil after expiry")
	}
}

func BenchmarkSet(b *testing.B) {
	s := NewState()
	cfg := &Config{Type: "latency", Value: 2000, Duration: 30}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Set("payment", cfg)
	}
}

func BenchmarkGet(b *testing.B) {
	s := NewState()
	cfg := &Config{Type: "latency", Value: 2000, Duration: 30}
	s.Set("payment", cfg)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Get("payment")
	}
}
