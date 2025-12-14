package main

import (
	"fmt"
	"time"
)

func runSelectStatement() {
	fmt.Println("---------------  Using Select Statement ---------------")

	// // Basic select usage
	// runBasicSelect()

	// // Fan-in pattern
	// fanInPattern()

	// Worker pool pattern
	workerPoolPattern()
}

func runBasicSelect() {
	fmt.Println("\n--- Basic Select Statement ---")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "Message from Channel 1"
		close(ch1)
	}()

	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "Message from Channel 2"
		close(ch2)
	}()

	time.Sleep(2 * time.Second)

	select {
	case msg1 := <-ch1:
		fmt.Println("Received:", msg1)
	case msg2 := <-ch2:
		fmt.Println("Received:", msg2)
	case <-time.After(1500 * time.Millisecond):
		fmt.Println("Timeout: No messages received in 1.5 seconds")

		// default:
		// 	fmt.Println("No channels ready, executing default case")
	}

}

func fanInPattern() {
	fmt.Println("\n--- Fan-In Pattern with Select ---")

	chan1 := make(chan int)
	chan2 := make(chan int)
	chan3 := make(chan int)

	// senders
	go func() {
		for i := 0; i < 50; i += 10 {
			chan1 <- i
			time.Sleep(100 * time.Millisecond)
		}
		close(chan1)
	}()

	go func() {
		for i := 50; i < 100; i += 10 {
			chan2 <- i
			time.Sleep(150 * time.Millisecond)
		}
		close(chan2)
	}()

	// transformer
	go func() {
		defer close(chan3)
		for chan1 != nil || chan2 != nil {
			select {
			case val, ok := <-chan1:
				if ok {
					fmt.Printf("\nSending to output channel: %d", val)
					chan3 <- val
				} else {
					chan1 = nil
				}
			case val, ok := <-chan2:
				if ok {
					fmt.Printf("\nSending to output channel: %d", val)
					chan3 <- val
				} else {
					chan2 = nil
				}
			}
		}
	}()

	// receiver
	for val := range chan3 {
		fmt.Printf("\nReceived value: %d\n", val)
	}

}

func workerPoolPattern() {
	fmt.Println("\n--- Worker Pool Pattern ---")

	numJobs := 10
	numWorkers := 3
	jobs := make(chan int, numJobs)
	results := make(chan int, numJobs)

	// worker
	for w := 1; w <= numWorkers; w++ {
		go func(id int, jobs <-chan int, results chan<- int) {
			for job := range jobs {
				fmt.Printf("Worker %d started job %d\n", id, job)
				time.Sleep(time.Duration(job) * 400 * time.Millisecond)
				fmt.Printf("Worker %d finished job %d\n", id, job)
				results <- job * 2
			}
		}(w, jobs, results)
	}

	// sending jobs
	for j := 1; j <= numJobs; j++ {
		jobs <- j
	}
	close(jobs)

	// collecting results
	for a := 1; a <= numJobs; a++ {
		res := <-results
		fmt.Printf("Result received: %d\n", res)
	}

}
