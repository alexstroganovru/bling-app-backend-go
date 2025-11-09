#!/bin/bash
# Load testing script for authentication endpoints
# Usage: ./scripts/load-test.sh [concurrent_users] [requests_per_user]

set -e

CONCURRENT_USERS=${1:-100}
REQUESTS_PER_USER=${2:-10}
BASE_URL=${BASE_URL:-http://localhost:8080}

echo "========================================="
echo "Authentication Load Test"
echo "========================================="
echo "Base URL: $BASE_URL"
echo "Concurrent Users: $CONCURRENT_USERS"
echo "Requests per User: $REQUESTS_PER_USER"
echo "Total Requests: $((CONCURRENT_USERS * REQUESTS_PER_USER))"
echo "========================================="
echo ""

# Check if server is running
if ! curl -s -o /dev/null -w "%{http_code}" "$BASE_URL/" > /dev/null 2>&1; then
    echo "Error: Server is not running at $BASE_URL"
    echo "Please start the server first"
    exit 1
fi

echo "Running load test..."
echo ""

# Run load test using Go
go run - <<'EOF'
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type Stats struct {
	totalRequests   int64
	successRequests int64
	failedRequests  int64
	totalDuration   int64
}

func main() {
	concurrentUsers := 100
	requestsPerUser := 10
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}

	if len(os.Args) > 1 {
		fmt.Sscanf(os.Args[1], "%d", &concurrentUsers)
	}
	if len(os.Args) > 2 {
		fmt.Sscanf(os.Args[2], "%d", &requestsPerUser)
	}

	stats := &Stats{}
	var wg sync.WaitGroup

	startTime := time.Now()

	for i := 0; i < concurrentUsers; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()
			runUserScenario(baseURL, userID, requestsPerUser, stats)
		}(i)
	}

	wg.Wait()
	totalTime := time.Since(startTime)

	// Print results
	fmt.Println("\n========================================")
	fmt.Println("Load Test Results")
	fmt.Println("========================================")
	fmt.Printf("Total Requests:    %d\n", stats.totalRequests)
	fmt.Printf("Successful:        %d (%.2f%%)\n", stats.successRequests,
		float64(stats.successRequests)/float64(stats.totalRequests)*100)
	fmt.Printf("Failed:            %d (%.2f%%)\n", stats.failedRequests,
		float64(stats.failedRequests)/float64(stats.totalRequests)*100)
	fmt.Printf("Total Time:        %v\n", totalTime)
	fmt.Printf("Requests/second:   %.2f\n", float64(stats.totalRequests)/totalTime.Seconds())
	fmt.Printf("Avg Response Time: %.2fms\n",
		float64(stats.totalDuration)/float64(stats.totalRequests)/1000000)
	fmt.Println("========================================")
}

func runUserScenario(baseURL string, userID int, requests int, stats *Stats) {
	username := fmt.Sprintf("loadtest_user_%d_%d", userID, time.Now().Unix())
	password := "LoadTest123"

	// Register
	registerReq := map[string]interface{}{
		"username":     username,
		"password":     password,
	}
	registerBody, _ := json.Marshal(registerReq)

	start := time.Now()
	resp, err := http.Post(baseURL+"/api/v1/auth/register", "application/json",
		bytes.NewBuffer(registerBody))
	duration := time.Since(start)

	atomic.AddInt64(&stats.totalRequests, 1)
	atomic.AddInt64(&stats.totalDuration, duration.Nanoseconds())

	if err != nil || resp.StatusCode != http.StatusCreated {
		atomic.AddInt64(&stats.failedRequests, 1)
		if resp != nil {
			resp.Body.Close()
		}
		return
	}
	atomic.AddInt64(&stats.successRequests, 1)

	var authResp map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&authResp)
	resp.Body.Close()

	token, _ := authResp["token"].(string)

	// Login and validate requests
	for i := 0; i < requests-1; i++ {
		// Alternate between login and validate
		if i%2 == 0 {
			// Login
			loginReq := map[string]interface{}{
				"username": username,
				"password": password,
			}
			loginBody, _ := json.Marshal(loginReq)

			start := time.Now()
			resp, err := http.Post(baseURL+"/api/v1/auth/login", "application/json",
				bytes.NewBuffer(loginBody))
			duration := time.Since(start)

			atomic.AddInt64(&stats.totalRequests, 1)
			atomic.AddInt64(&stats.totalDuration, duration.Nanoseconds())

			if err != nil || resp.StatusCode != http.StatusOK {
				atomic.AddInt64(&stats.failedRequests, 1)
			} else {
				atomic.AddInt64(&stats.successRequests, 1)
			}
			if resp != nil {
				resp.Body.Close()
			}
		} else {
			// Validate
			req, _ := http.NewRequest("GET", baseURL+"/api/v1/auth/validate", nil)
			req.Header.Set("Authorization", "Bearer "+token)

			start := time.Now()
			resp, err := http.DefaultClient.Do(req)
			duration := time.Since(start)

			atomic.AddInt64(&stats.totalRequests, 1)
			atomic.AddInt64(&stats.totalDuration, duration.Nanoseconds())

			if err != nil || resp.StatusCode != http.StatusOK {
				atomic.AddInt64(&stats.failedRequests, 1)
			} else {
				atomic.AddInt64(&stats.successRequests, 1)
			}
			if resp != nil {
				resp.Body.Close()
			}
		}
	}
}
EOF