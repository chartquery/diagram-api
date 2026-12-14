// AI Diagram API – Go example
// Usage: CHARTQUERY_API_KEY=your-key go run diagram_ai.go
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

var client = &http.Client{Timeout: 120 * time.Second}

func call(method, target string, body []byte) []byte {
	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	req, _ := http.NewRequest(method, target, reader)
	req.Header.Set("x-api-key", os.Getenv("CHARTQUERY_API_KEY"))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		fmt.Fprintf(os.Stderr, "HTTP %d: %s\n", resp.StatusCode, data)
		os.Exit(1)
	}
	return data
}

func main() {
	_ = url.Values{}
	_ = json.Valid
	body := []byte(`{"output_format": "svg", "prompt": "A flowchart of a CI/CD pipeline: push to git, lint, unit tests, build docker image, push to registry, deploy to staging, run e2e tests, deploy to production"}`)
	data := call("POST", "https://api.chartquery.com/v1/diagram/ai", body)
	if err := os.WriteFile("ai-diagram.png", data, 0o644); err != nil {
		panic(err)
	}
	fmt.Println("Saved ai-diagram.png")
}
