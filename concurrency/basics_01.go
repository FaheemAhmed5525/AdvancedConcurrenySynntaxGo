package main

import (
	"fmt"
	"time"
)

func concurrency() {
	fmt.Println("---------------  Baasic Goroutines ---------------")

	// sequential flow
	performSequentially()

	// concurrent flow
	performConcurrently()

	// anonymous goroutine
	runAnonymousGoroutine()
}

func performSequentially() {
	fmt.Println("Starting sequential tasks...")

	printNumbersFor("Task 1-Sequential")
	printNumbersFor("Task 2-Sequential")

	fmt.Println("Sequential tasks completed.")
}

func performConcurrently() {
	fmt.Println("Starting concurrent tasks...")

	go printNumbersFor("Task 1-Concurrent")
	go printNumbersFor("Task 2-Concurrent")

	// Wait for a while to let goroutines finish
	time.Sleep(2 * time.Second)

	fmt.Println("Concurrent tasks initiated.")

}

func runAnonymousGoroutine() {
	fmt.Println("\n--- Anonymous Goroutines ---")

	for i := 1; i <= 3; i++ {
		go func(n int) {
			fmt.Printf("Worker %d starting\n", n)
			time.Sleep(time.Second)
			fmt.Printf("Worker %d done\n", n)
		}(i)
	}

	// Wait for a while to let goroutines finish
	time.Sleep(2 * time.Second)
}

func printNumbersFor(prefix string) {
	for i := 1; i <= 5; i++ {
		fmt.Printf("%s: %d\n", prefix, i)
		time.Sleep(300 * time.Millisecond)
	}
}
