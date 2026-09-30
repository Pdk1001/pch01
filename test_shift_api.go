package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func main() {
	baseURL := "http://10.109.10.11:8083"
	
	endpoints := []string{
		"/api/health",
		"/api/downtime/active",
		"/api/downtime/summary/shift",
	}
	
	for _, endpoint := range endpoints {
		fmt.Printf("\n=== %s ===\n", endpoint)
		
		resp, err := http.Get(baseURL + endpoint)
		if err != nil {
			fmt.Printf("❌ Error: %v\n", err)
			continue
		}
		defer resp.Body.Close()
		
		body, _ := io.ReadAll(resp.Body)
		
		if resp.StatusCode == 200 {
			var result interface{}
			if err := json.Unmarshal(body, &result); err == nil {
				prettyJSON, _ := json.MarshalIndent(result, "", "  ")
				fmt.Println(string(prettyJSON))
			}
		} else {
			fmt.Printf("Status: %d\n%s\n", resp.StatusCode, string(body))
		}
	}
}
