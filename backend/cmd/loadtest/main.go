package main

import (
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type result struct {
	duration time.Duration
	status   int
	err      error
}

func main() {
	baseURL := flag.String("base-url", "http://localhost:8000", "Base URL of the order-service API")
	orderID := flag.String("order-id", "benchmark-order", "Order ID to request during the test")
	requests := flag.Int("requests", 5000, "Total number of requests to send")
	concurrency := flag.Int("concurrency", 50, "Number of concurrent workers")
	timeout := flag.Duration("timeout", 3*time.Second, "Per-request timeout")
	flag.Parse()

	if *requests <= 0 {
		fmt.Fprintln(os.Stderr, "requests must be greater than 0")
		os.Exit(1)
	}
	if *concurrency <= 0 {
		fmt.Fprintln(os.Stderr, "concurrency must be greater than 0")
		os.Exit(1)
	}

	target := fmt.Sprintf("%s/order/%s", trimTrailingSlash(*baseURL), *orderID)
	client := &http.Client{
		Timeout: *timeout,
		Transport: &http.Transport{
			MaxIdleConns:        *concurrency * 2,
			MaxIdleConnsPerHost: *concurrency * 2,
			MaxConnsPerHost:     *concurrency * 2,
			IdleConnTimeout:     30 * time.Second,
		},
	}

	jobs := make(chan int, *requests)
	results := make([]result, *requests)

	var okCount atomic.Int64
	var failedCount atomic.Int64
	var status5xx atomic.Int64

	startedAt := time.Now()

	var wg sync.WaitGroup
	for worker := 0; worker < *concurrency; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			for idx := range jobs {
				begin := time.Now()
				resp, err := client.Get(target)
				elapsed := time.Since(begin)

				if err != nil {
					results[idx] = result{duration: elapsed, err: err}
					failedCount.Add(1)
					continue
				}

				results[idx] = result{duration: elapsed, status: resp.StatusCode}
				_ = resp.Body.Close()

				if resp.StatusCode >= http.StatusInternalServerError {
					status5xx.Add(1)
				}

				if resp.StatusCode == http.StatusOK {
					okCount.Add(1)
					continue
				}

				failedCount.Add(1)
			}
		}()
	}

	for i := 0; i < *requests; i++ {
		jobs <- i
	}
	close(jobs)

	wg.Wait()
	totalElapsed := time.Since(startedAt)

	durations := make([]time.Duration, 0, len(results))
	for _, res := range results {
		if res.err == nil {
			durations = append(durations, res.duration)
		}
	}

	sort.Slice(durations, func(i, j int) bool {
		return durations[i] < durations[j]
	})

	fmt.Printf("target: %s\n", target)
	fmt.Printf("requests: %d\n", *requests)
	fmt.Printf("concurrency: %d\n", *concurrency)
	fmt.Printf("duration: %s\n", totalElapsed)
	fmt.Printf("throughput: %.2f req/s\n", float64(*requests)/totalElapsed.Seconds())
	fmt.Printf("ok: %d\n", okCount.Load())
	fmt.Printf("failed: %d\n", failedCount.Load())
	fmt.Printf("status_5xx: %d\n", status5xx.Load())

	if len(durations) == 0 {
		return
	}

	fmt.Printf("latency_min: %s\n", durations[0])
	fmt.Printf("latency_avg: %s\n", average(durations))
	fmt.Printf("latency_p50: %s\n", percentile(durations, 0.50))
	fmt.Printf("latency_p95: %s\n", percentile(durations, 0.95))
	fmt.Printf("latency_p99: %s\n", percentile(durations, 0.99))
	fmt.Printf("latency_max: %s\n", durations[len(durations)-1])
}

func average(durations []time.Duration) time.Duration {
	var total time.Duration
	for _, d := range durations {
		total += d
	}
	return total / time.Duration(len(durations))
}

func percentile(durations []time.Duration, p float64) time.Duration {
	if len(durations) == 0 {
		return 0
	}

	idx := int(float64(len(durations)-1) * p)
	return durations[idx]
}

func trimTrailingSlash(baseURL string) string {
	for len(baseURL) > 0 && baseURL[len(baseURL)-1] == '/' {
		baseURL = baseURL[:len(baseURL)-1]
	}
	return baseURL
}
