package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

type URLCheckResult struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Error      error
}

func runConcorrentURLChecker() {
	fmt.Println("---------  Concorrent URL Checker ----------")

	urls := []string{
		"https://www.google.com",
		"https://www.github.com",
		"https://www.stackoverflow.com",
		"https://nonexistent.url.test", // an error case
		"https://www.reddit.com",
		"https://www.medium.com",
		"https://www.wikipedia.org",
		"https://www.linkedin.com",
		"https://www.twitter.com",
		"https://www.facebook.com",
		"https://www.instagram.com",
	}

	// // check concorrently
	// checkConcorrently(urls)

	// // // check with worker pool
	// checkURLWithWorkerPool(urls, 3)

	// check with rate limit
	checkURLWithRateLimit(urls, 3, 500*time.Millisecond)

}

func checkConcorrently(urls []string) {
	fmt.Println("------ Checking URL Concurrenly ---------")

	var waitGroup sync.WaitGroup

	resultsChan := make(chan URLCheckResult, len(urls))

	for _, url := range urls {
		waitGroup.Add(1)
		go func(url string) {
			defer waitGroup.Done()

			startTime := time.Now()
			resp, err := http.Get(url)
			duration := time.Since(startTime)

			statusCode := 0
			if err == nil {
				statusCode = resp.StatusCode
				resp.Body.Close()
			}

			resultsChan <- URLCheckResult{
				URL:        url,
				StatusCode: statusCode,
				Duration:   duration,
				Error:      err,
			}
		}(url)
	}

	go func() {
		waitGroup.Wait()
		close(resultsChan)
	}()

	// results
	for result := range resultsChan {
		if result.Error != nil {
			fmt.Printf("URL: %s | Error: %v | Duration: %v\n", result.URL, result.Error, result.Duration)
		} else {
			fmt.Printf("URL: %s | Status Code: %d | Duration: %v\n", result.URL, result.StatusCode, result.Duration)
		}
	}
}

// Check URLs using Worker Pool pattern
func checkURLWithWorkerPool(urls []string, numWorkers int) {
	fmt.Println("------ Checking URL with Worker Pool ---------")

	jobs := make(chan string, len(urls))
	results := make(chan URLCheckResult, len(urls))

	var waitGroup sync.WaitGroup

	for idx := 1; idx <= numWorkers; idx++ {
		waitGroup.Add(1)

		go checkURLWorker(idx, jobs, results, &waitGroup)
	}

	for _, url := range urls {
		jobs <- url
	}
	close(jobs)

	go func() {
		waitGroup.Wait()
		close(results)
	}()

	for result := range results {
		if result.Error != nil {
			fmt.Printf("URL: %s | Error: %v | Duration: %v\n", result.URL, result.Error, result.Duration)
		} else {
			fmt.Printf("URL: %s | Status Code: %d | Duration: %v\n", result.URL, result.StatusCode, result.Duration)
		}
	}
}

func checkURLWorker(id int, jobs <-chan string, results chan<- URLCheckResult, waitGroup *sync.WaitGroup) {
	defer waitGroup.Done()
	client := &http.Client{Timeout: 5 * time.Second}

	for url := range jobs {
		startTime := time.Now()
		resp, err := client.Get(url)
		duration := time.Since(startTime)

		statusCode := 0
		if err == nil {
			statusCode = resp.StatusCode
			resp.Body.Close()
		}

		results <- URLCheckResult{
			URL:        url,
			StatusCode: statusCode,
			Duration:   duration,
			Error:      err,
		}
	}
}

// Checking url with rate limit
func checkURLWithRateLimit(urls []string, concurrency int, rateLimit time.Duration) {
	fmt.Println("------ Checking URL with Rate Limiting ---------")

	// semaphore pattern
	semaphore := make(chan struct{}, concurrency)
	result := make(chan URLCheckResult, len(urls))

	var waitGroup sync.WaitGroup

	for _, url := range urls {
		waitGroup.Add(1)

		go func(url string) {
			defer waitGroup.Done()

			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			time.Sleep(rateLimit)

			startTime := time.Now()
			resp, err := http.Get(url)
			duration := time.Since(startTime)

			statusCode := 0
			if err == nil {
				statusCode = resp.StatusCode
				resp.Body.Close()
			}

			result <- URLCheckResult{
				URL:        url,
				StatusCode: statusCode,
				Duration:   duration,
				Error:      err,
			}
		}(url)
	}

	go func() {
		waitGroup.Wait()
		close(result)
	}()

	for res := range result {
		if res.Error != nil {
			fmt.Printf("URL: %s | Error: %v | Duration: %v\n", res.URL, res.Error, res.Duration)
		} else {
			fmt.Printf("URL: %s | Status Code: %d | Duration: %v\n", res.URL, res.StatusCode, res.Duration)
		}
	}
}
