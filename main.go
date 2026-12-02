package main

import (
	"fmt"
	"net/http"
	"time"
)

type CheckResult struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Err        error
}

type Checker interface {
	Check(url string) CheckResult
}

type HTTPChecker struct {
	client *http.Client
}

func NewHTTPChecker(timeout time.Duration) *HTTPChecker {
	return &HTTPChecker{client: &http.Client{Timeout: timeout}}
}

func (h *HTTPChecker) Check(url string) CheckResult {
	start := time.Now()
	resp, err := h.client.Get(url)
	duration := time.Since(start)

	if err != nil {
		return CheckResult{URL: url, Duration: duration, Err: err}
	}
	defer resp.Body.Close()

	return CheckResult{URL: url, StatusCode: resp.StatusCode, Duration: duration}
}

func main() {
	fmt.Println("=== HTTP URL Health Checker ===")
	fmt.Println()

	urls := []string{
		"https://go.dev",
		"https://github.com",
		"https://www.google.com",
		"https://httpbin.org/status/404",
		"https://invalid-fake-host-test.org",
	}

	var checker Checker = NewHTTPChecker(5 * time.Second)

	fmt.Println("[Послідовна перевірка адрес...]")
	total := time.Now()
	for _, url := range urls {
		res := checker.Check(url)
		if res.Err != nil {
			fmt.Printf("-> %s: Помилка (%v)\n", res.URL, res.Err)
			continue
		}
		fmt.Printf("-> %s: Status %d %s (час: %v)\n",
			res.URL, res.StatusCode, http.StatusText(res.StatusCode), res.Duration.Round(time.Millisecond))
	}
	fmt.Printf("\nЗагальний час роботи: %v\n", time.Since(total).Round(time.Millisecond))
}
