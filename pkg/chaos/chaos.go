package chaos

import (
	"sync"
	"time"
)

type Config struct {
	Type     string    `json:"type"`
	Value    float64   `json:"value"`
	Duration int       `json:"duration"`
	ExpiresAt time.Time `json:"expires_at"`
}

type State struct {
	mu      sync.RWMutex
	configs map[string]*Config
}

func NewState() *State {
	return &State{
		configs: make(map[string]*Config),
	}
}

func (s *State) Set(service string, cfg *Config) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cfg.ExpiresAt = time.Now().Add(time.Duration(cfg.Duration) * time.Second)
	s.configs[service] = cfg
}

func (s *State) Get(service string) *Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cfg, ok := s.configs[service]
	if !ok {
		return nil
	}
	if time.Now().After(cfg.ExpiresAt) {
		delete(s.configs, service)
		return nil
	}
	return cfg
}

func (s *State) Clear(service string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.configs, service)
}

func (s *State) GetAll() map[string]*Config {
	s.mu.RLock()
	defer s.mu.RUnlock()
	result := make(map[string]*Config)
	for svc, cfg := range s.configs {
		if time.Now().Before(cfg.ExpiresAt) {
			result[svc] = cfg
		}
	}
	return result
}

func (s *State) ApplyLatency(service string) time.Duration {
	cfg := s.Get(service)
	if cfg == nil || cfg.Type != "latency" {
		return 0
	}
	return time.Duration(cfg.Value) * time.Millisecond
}

func (s *State) ShouldError(service string) bool {
	cfg := s.Get(service)
	if cfg == nil || cfg.Type != "error_rate" {
		return false
	}
	return true
}

func (s *State) GetErrorRate(service string) float64 {
	cfg := s.Get(service)
	if cfg == nil || cfg.Type != "error_rate" {
		return 0
	}
	return cfg.Value
}
