package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"
)

func parallelTasks() {
	fmt.Println("\n------- Parallel API Calls -----------")

	var waitGroup sync.WaitGroup
	client := &http.Client{Timeout: 5 * time.Second}

	urls := []string{
		"https://api.github.com",
		"https://jsonplaceholder.typicode.com/posts",
		"https://jsonplaceholder.typicode.com/comments",
		"https://jsonplaceholder.typicode.com/albums",
		"https://jsonplaceholder.typicode.com/photos",
	}

	result := make([]string, len(urls))
	errors := make([]error, len(urls))

	for idx, url := range urls {
		waitGroup.Add(1)
		go func(idx int, url string) {
			defer waitGroup.Done()

			resp, err := client.Get(url)
			if err != nil {
				errors[idx] = err
				return
			}
			defer resp.Body.Close()

			result[idx] = fmt.Sprintf("Status Code: %d for URL: %s", resp.StatusCode, url)
		}(idx, url)
	}

	waitGroup.Wait()

	fmt.Println("\nAPI Call Results:")

	for i, res := range result {
		if errors[i] != nil {
			fmt.Printf("Error for URL %d: %v\n", i+1, errors[i])
		} else {
			fmt.Printf("Result for URL %d: %s\n", i+1, res)
		}
	}

}
