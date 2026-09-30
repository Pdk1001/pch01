package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	baseURL := "http://10.109.10.11:8083"
	
	fmt.Println("=== Testing Downtime Tracker API ===\n")
	
	// Test 1: Health check
	fmt.Println("1. Health Check:")
	testEndpoint(baseURL + "/api/health")
	
	// Test 2: Active stoppages
	fmt.Println("\n2. Active Stoppages:")
	testEndpoint(baseURL + "/api/downtime/active")
	
	// Test 3: Downtime reasons
	fmt.Println("\n3. Downtime Reasons:")
	testEndpoint(baseURL + "/api/downtime/reasons")
	
	// Test 4: Events with today's date
	fmt.Println("\n4. Events (with today's date):")
	today := time.Now().Format("2006-01-02")
	testEndpoint(baseURL + "/api/downtime/events?date=" + today + "&limit=3")
	
	fmt.Println("\n=== API Testing Complete ===")
}

func testEndpoint(url string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Printf("  ❌ ERROR: %v\n", err)
		return
	}
	defer resp.Body.Close()
	
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("  ❌ ERROR reading response: %v\n", err)
		return
	}
	
	fmt.Printf("  Status: %d %s\n", resp.StatusCode, resp.Status)
	
	if resp.StatusCode == 200 {
		// Pretty print JSON
		var result interface{}
		if err := json.Unmarshal(body, &result); err == nil {
			prettyJSON, _ := json.MarshalIndent(result, "  ", "  ")
			fmt.Printf("  Response:\n  %s\n", string(prettyJSON))
		} else {
			fmt.Printf("  Response: %s\n", string(body))
		}
	} else {
		fmt.Printf("  Error: %s\n", string(body))
	}
}
