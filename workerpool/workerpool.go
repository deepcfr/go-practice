package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// buffer size 1 so the goroutine can still drop its value and exit if timeout wins (no goroutine leak)
func FetchWithTimeout(ctx context.Context, delay time.Duration) (string, error) {
	ch := make(chan string, 1)

	go func() {
		time.Sleep(delay)
		ch <- "data loaded"
	}()

	// select waits for whichever channel fires first
	select {
	case res := <-ch:
		return res, nil
	case <-ctx.Done():
		// ctx.Done() closes when timeout hits or cancel() is called
		return "", ctx.Err()
	}
}

type Job struct {
	ID int
}

type Result struct {
	JobID  int
	Output int
}

// jobs <-chan (read only), results chan<- (send only)
// loop stops automatically when jobs is closed and empty
func worker(id int, jobs <-chan Job, results chan<- Result) {
	for j := range jobs {
		time.Sleep(100 * time.Millisecond)
		fmt.Printf("worker %d processed job %d\n", id, j.ID)
		results <- Result{JobID: j.ID, Output: j.ID * 10}
	}
}

func main() {
	// create a 200ms alarm; defer cancel() frees the timer early if work finishes fast
	ctx1, cancel1 := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel1()
	res, err := FetchWithTimeout(ctx1, 50*time.Millisecond)
	fmt.Println("fast:", res, "| err:", err)

	ctx2, cancel2 := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel2()
	res2, err2 := FetchWithTimeout(ctx2, 400*time.Millisecond)
	fmt.Println("slow:", res2, "| err:", err2)

	fmt.Println()

	const numJobs = 9
	const numWorkers = 3

	jobs := make(chan Job, numJobs)
	results := make(chan Result, numJobs)

	var wg sync.WaitGroup
	start := time.Now()

	// start 3 workers reading from the same jobs channel
	for w := 1; w <= numWorkers; w++ {
		wg.Go(func() {
			worker(w, jobs, results)
		})
	}

	// push all jobs, then close jobs so workers know no more work is coming
	for j := 1; j <= numJobs; j++ {
		jobs <- Job{ID: j}
	}
	close(jobs)

	// wait until all workers finish, then close results so range stops
	wg.Wait()
	close(results)

	for r := range results {
		fmt.Println("result:", r)
	}
	fmt.Println("total time:", time.Since(start))
}
