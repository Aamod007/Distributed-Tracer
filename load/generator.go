package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"time"
)

var (
	totalRequests  int64
	failedRequests int64
)

type OrderRequest struct {
	UserID string  `json:"user_id"`
	Item   string  `json:"item"`
	Amount float64 `json:"amount"`
}

func sendRequest(client *http.Client, gatewayURL string, errorRate float64) {
	userIDs := []string{"u1", "u2", "u3"}
	items := []string{"widget", "gadget", "doohickey", "thingamajig"}

	req := OrderRequest{
		UserID: userIDs[rand.Intn(len(userIDs))],
		Item:   items[rand.Intn(len(items))],
		Amount: float64(rand.Intn(10000)) / 100.0,
	}

	body, err := json.Marshal(req)
	if err != nil {
		log.Printf("Failed to marshal request: %v", err)
		return
	}

	resp, err := client.Post(gatewayURL+"/orders", "application/json", bytes.NewReader(body))
	if err != nil {
		atomic.AddInt64(&failedRequests, 1)
		atomic.AddInt64(&totalRequests, 1)
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		atomic.AddInt64(&failedRequests, 1)
	}
	atomic.AddInt64(&totalRequests, 1)
}

func main() {
	rps := flag.Int("rps", 10, "Requests per second")
	duration := flag.Int("duration", 60, "Duration in seconds")
	errorRate := flag.Float64("error-rate", 0.05, "Target error rate (0-1)")
	gatewayURL := flag.String("gateway", "http://localhost:8080", "Gateway URL")
	flag.Parse()

	fmt.Printf("Load Generator Configuration:\n")
	fmt.Printf("  RPS:       %d\n", *rps)
	fmt.Printf("  Duration:  %ds\n", *duration)
	fmt.Printf("  Error Rate: %.0f%%\n", *errorRate*100)
	fmt.Printf("  Gateway:   %s\n", *gatewayURL)
	fmt.Println()

	client := &http.Client{Timeout: 30 * time.Second}
	var wg sync.WaitGroup
	stop := make(chan struct{})

	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		start := time.Now()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				elapsed := time.Since(start).Seconds()
				if elapsed >= float64(*duration) {
					close(stop)
					return
				}

				total := atomic.LoadInt64(&totalRequests)
				failed := atomic.LoadInt64(&failedRequests)
				successRate := float64(total-failed) / float64(total) * 100
				if total == 0 {
					successRate = 100
				}
				fmt.Printf("[%3.0fs] Total: %6d | Failed: %4d | Success: %.1f%%\n",
					elapsed, total, failed, successRate)
			}
		}
	}()

	for i := 0; i < *rps; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()

			for {
				select {
				case <-stop:
					return
				case <-ticker.C:
					sendRequest(client, *gatewayURL, *errorRate)
				}
			}
		}()
	}

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt)

	select {
	case <-sig:
		fmt.Println("\nInterrupted, shutting down...")
	case <-stop:
		fmt.Println("\nDuration complete.")
	}

	close(stop)
	wg.Wait()

	total := atomic.LoadInt64(&totalRequests)
	failed := atomic.LoadInt64(&failedRequests)
	fmt.Printf("\nFinal Results:\n")
	fmt.Printf("  Total Requests: %d\n", total)
	fmt.Printf("  Failed:         %d\n", failed)
	fmt.Printf("  Success Rate:   %.1f%%\n", float64(total-failed)/float64(total)*100)
}
