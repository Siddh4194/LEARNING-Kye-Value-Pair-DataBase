package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func worker(url string, wg *sync.WaitGroup, results chan<- time.Duration) {
	defer wg.Done()
	start := time.Now()
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Request error:", err)
		return
	}
	resp.Body.Close()
	results <- time.Since(start)
}

func main() {
	concurrency := 7000
	url := "http://localhost:8080/get?key=12&value=123"
	duration := 20 * time.Second

	var wg sync.WaitGroup
	results := make(chan time.Duration, 100000)
	stop := time.After(duration)

	for {
		select {
		case <-stop:
			goto DONE
		default:
			for i := 0; i < concurrency; i++ {
				wg.Add(1)
				go worker(url, &wg, results)
			}
			time.Sleep(1 * time.Second)
		}
	}

DONE:
	wg.Wait()
	close(results)

	var total time.Duration
	var count int
	for r := range results {
		total += r
		count++
	}

	fmt.Printf("Requests completed: %d, Average latency: %v\n", count, total/time.Duration(count))
}
