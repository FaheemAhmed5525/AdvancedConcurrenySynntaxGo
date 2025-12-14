package main

import (
	"fmt"
	"time"
)

func runChannels() {
	fmt.Println("---------------  Using Channels ---------------")

	// unbuffered channel
	runUnbufferedChannel()

	// buffered channel
	runBufferedChannel()

	// channels direction
	runChannelDirections()

	// closing channels
	runClosingChannels()

	// some experiments
	makeExperiments()
}

func runUnbufferedChannel() {
	fmt.Println("\n -------- Unbuffered Channesl---------------")

	ch := make(chan string)

	go func() {
		fmt.Println("---Goroutine: sending data---")
		ch <- "Hello from goroutine"
		fmt.Println("---Goroutine: data sent---")
	}()

	fmt.Println("---Main: waiting to receive data---")
	msg := <-ch
	fmt.Printf("---Main: received data: %s---\n", msg)
}

func runBufferedChannel() {
	fmt.Println("\n -------- Buffered Channels---------------")

	ch := make(chan int, 2)

	numbers := []int{10, 20, 30, 40, 50, 60}

	go func() {
		for _, num := range numbers {
			fmt.Printf("---Goroutine: sending %d---\n", num)
			ch <- num
			fmt.Printf("---Goroutine: sent %d---\n", num)
		}
		close(ch)
	}()

	for num := range ch {
		fmt.Printf("---Main: received %d---\n", num)
	}
}

func runChannelDirections() {
	fmt.Println("\n -------- Channel Directions---------------")

	ch := make(chan int, 1)

	// sender
	go func(sendCh chan<- int) {
		for i := 0; i < 5; i++ {
			sendCh <- i * 10
			fmt.Printf("---Goroutine: sent %d---\n", i*10)
			// time.Sleep(120 * time.Microsecond)
		}
		close(sendCh)
	}(ch)

	// receiver
	for val := range ch {
		fmt.Printf("---Main: received %d---\n", val)
	}

}

func runClosingChannels() {
	fmt.Println("\n -------- Closing Channels---------------")

	jobs := make(chan int, 5)
	done := make(chan bool)

	// worker
	go func(jobs <-chan int, done chan<- bool) {
		for {
			job, more := <-jobs
			if more {
				fmt.Printf("---Worker: Procesing job %d---\n", job)
				time.Sleep(200 * time.Microsecond)
			} else {
				fmt.Println("---Worker: no more jobs, exiting---")
				done <- true
				return
			}
		}
	}(jobs, done)

	// sending jobs
	for j := 1; j <= 5; j++ {
		jobs <- j
		fmt.Printf("---Main: sent job %d---\n", j)
	}
	close(jobs)
	// fmt.Println("Reading from close jobs: " + string(<-jobs))

	fmt.Println("---Main: all jobs sent---")

	<-done
}

func makeExperiments() {
	ch := make(chan int, 2)
	close(ch)
	// ch <- 10 // panic: send on closed channel

	close(ch) // closing a closed channel causes panic
}
