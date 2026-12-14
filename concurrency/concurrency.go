package main

import (
	"fmt"
	"sync"
	"time"
)

// goroutines are lightweight threads(starting from 2 kb) managed by the go runtime itself not the os
// main itself is a goroutine, if the main func exists all the goroutines are terminated

// waitgroup is used to co-ordinate multiple goroutines

func Generate(nums ...int) <-chan int {
	out := make(chan int) // bi-directional

	go func() {
		defer close(out)
		for _, num := range nums {
			out <- num
		}
	}()

	return out
}

func Square(in <-chan int) <-chan int {
	out := make(chan int)

	go func() {
		defer close(out)
		for n := range in {
			out <- n * n
		}
	}()

	return out
}

func main() {
	services := []string{"api", "db", "cache", "auth"}
	results := make(chan string, len(services))

	start := time.Now()
	wg := sync.WaitGroup{}

	for _, svc := range services {
		wg.Go(func() {
			time.Sleep(150 * time.Millisecond)
			results <- fmt.Sprintf("%s: OK", svc)
		})
	}

	wg.Wait() // blocks the current goroutine until the counter reaches 0
	close(results)

	for res := range results {
		fmt.Println(res)
	}

	fmt.Println("total time: ", time.Since(start))

	for v := range Square(Generate(2, 3, 4, 5)) {
		fmt.Println(v)
	}
}
