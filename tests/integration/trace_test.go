package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"
)

const gatewayURL = "http://localhost:8080"

type OrderResponse struct {
	OrderID string `json:"order_id"`
	TraceID string `json:"trace_id"`
	Status  string `json:"status"`
}

func TestCreateOrder(t *testing.T) {
	client := &http.Client{Timeout: 10 * time.Second}

	reqBody := map[string]interface{}{
		"user_id": "u1",
		"item":    "widget",
		"amount":  9.99,
	}
	body, _ := json.Marshal(reqBody)

	resp, err := client.Post(gatewayURL+"/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("Expected 200, got %d: %s", resp.StatusCode, string(body))
	}

	var orderResp OrderResponse
	if err := json.NewDecoder(resp.Body).Decode(&orderResp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	if orderResp.OrderID == "" {
		t.Error("Expected order_id in response")
	}

	if orderResp.Status != "created" && orderResp.Status != "payment_failed" {
		t.Errorf("Expected status 'created' or 'payment_failed', got '%s'", orderResp.Status)
	}
}

func TestGetOrder(t *testing.T) {
	client := &http.Client{Timeout: 10 * time.Second}

	reqBody := map[string]interface{}{
		"user_id": "u1",
		"item":    "test-item",
		"amount":  19.99,
	}
	body, _ := json.Marshal(reqBody)

	createResp, err := client.Post(gatewayURL+"/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("Failed to create order: %v", err)
	}
	defer createResp.Body.Close()

	var orderResp OrderResponse
	if err := json.NewDecoder(createResp.Body).Decode(&orderResp); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}

	time.Sleep(500 * time.Millisecond)

	getResp, err := client.Get(gatewayURL + "/orders/" + orderResp.OrderID)
	if err != nil {
		t.Fatalf("Failed to get order: %v", err)
	}
	defer getResp.Body.Close()

	if getResp.StatusCode != http.StatusOK {
		t.Logf("Order may not exist yet or was payment_failed, status: %d", getResp.StatusCode)
	}
}

func TestChaosInjection(t *testing.T) {
	client := &http.Client{Timeout: 10 * time.Second}

	chaosReq := map[string]interface{}{
		"service":  "payment",
		"type":     "error_rate",
		"value":    0.8,
		"duration": 10,
	}
	body, _ := json.Marshal(chaosReq)

	resp, err := client.Post(gatewayURL+"/chaos", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("Failed to inject chaos: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected 200, got %d", resp.StatusCode)
	}

	time.Sleep(1 * time.Second)

	orderReq := map[string]interface{}{
		"user_id": "u1",
		"item":    "chaos-test",
		"amount":  5.00,
	}
	orderBody, _ := json.Marshal(orderReq)

	orderResp, err := client.Post(gatewayURL+"/orders", "application/json", bytes.NewReader(orderBody))
	if err != nil {
		t.Fatalf("Failed to create order during chaos: %v", err)
	}
	defer orderResp.Body.Close()

	var orderResult OrderResponse
	if err := json.NewDecoder(orderResp.Body).Decode(&orderResult); err != nil {
		t.Fatalf("Failed to decode order response: %v", err)
	}

	t.Logf("Order status during chaos: %s", orderResult.Status)
}

func TestMetricsEndpoint(t *testing.T) {
	client := &http.Client{Timeout: 10 * time.Second}

	resp, err := client.Get(gatewayURL + "/api/metrics")
	if err != nil {
		t.Fatalf("Failed to get metrics: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("Expected 200, got %d", resp.StatusCode)
	}

	var metrics map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&metrics); err != nil {
		t.Fatalf("Failed to decode metrics: %v", err)
	}

	if _, ok := metrics["services"]; !ok {
		t.Error("Expected 'services' in metrics response")
	}

	if _, ok := metrics["dependencies"]; !ok {
		t.Error("Expected 'dependencies' in metrics response")
	}
}
