package main

import (
	"fmt"
	"sync"
	"time"
)

func performWithWaitGroup() {

	println("---------------  Using WaitGroups ---------------")

	var wg sync.WaitGroup

	// launching workers
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go worker(i, &wg)
	}

	fmt.Println("waiting for all workers to finish")
	wg.Wait()
	println("All workers completed.")
}

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()

	fmt.Printf("Worker %d starting\n", id)
	time.Sleep(time.Duration(id) * 500 * time.Microsecond)
	fmt.Printf("Worker %d done\n", id)
}
