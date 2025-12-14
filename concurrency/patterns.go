package main

import (
	"fmt"
	"sync"
	"time"
)

func runPatterns() {
	fmt.Println("---------------- Patterns and Antipatterns -------------")

	// // Pattern: context for cancellation
	// runContextPattern()

	// // Once patterns
	// runOncePattern()

	// Pipeline pattern
	runPipelinePattern()
}

func runContextPattern() {
	fmt.Println("\n--- Context for Cancellation Pattern ---")

	done := make(chan bool)

	// worker with cancellation
	go func(done <-chan bool) {
		for {
			select {
			case <-done:
				fmt.Println("Worker: received cancellation")
				return
			default:
				fmt.Println("Worker: working...")
				time.Sleep(400 * time.Millisecond)
			}
		}
	}(done)

	// cancel after some time
	time.Sleep(2 * time.Second)
	close(done)

	time.Sleep(1 * time.Second)
	fmt.Println("Main: sending cancellation signal")
}

func runOncePattern() {
	fmt.Println("\n--- Once Pattern ---")

	var once sync.Once
	var waitGroup sync.WaitGroup

	for i := 1; i <= 5; i++ {
		waitGroup.Add(1)
		go func(id int) {
			defer waitGroup.Done()
			fmt.Printf("Task %d: starting\n", id)
			once.Do(func() {
				fmt.Printf("Task %d: initializing shared resource\n", id)
				time.Sleep(100 * time.Millisecond) // Simulate initialization time
			})
			fmt.Printf("Task %d: using shared resource\n", id)
		}(i)
	}
	waitGroup.Wait()
}

func runPipelinePattern() {
	fmt.Println("\n--- Pipeline Pattern ---")

	// number generator
	numGenerator := func() <-chan int {
		out := make(chan int)
		go func() {
			for i := 1; i <= 10; i++ {
				out <- i
			}
			close(out)
		}()
		return out
	}

	// square numbers
	square := func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			for num := range in {
				out <- num * num
			}
			close(out)
		}()
		return out
	}

	// print results
	printResults := func(in <-chan int) {
		for num := range in {
			fmt.Printf("Result: %d\n", num)
		}
	}

	// build pipeline
	nums := numGenerator()
	squaredNums := square(nums)
	printResults(squaredNums)

}
