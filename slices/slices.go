package main

import "fmt"

/**
slice is a small 3-field header -> ptr to an underlying array in memory, len, and cap
when we pass a slice into a func, Go copies the header, not the underlying array
- editing elements (e.g. Reverse) mutates the shared array -> caller sees it without returning
- changing length/capacity (e.g. append) only updates the copied header (or allocates a new array) -> must return the slice
*/

func Chunk(items []string, batchSize int) [][]string {
	if batchSize <= 0 {
		return nil
	}

	if len(items) == 0 {
		return [][]string{}
	}

	numBatches := (len(items) + batchSize - 1) / batchSize
	batches := make([][]string, 0, numBatches)

	for i := 0; i < len(items); i += batchSize {
		end := min(i+batchSize, len(items))
		batches = append(batches, items[i:end])
	}

	return batches
}

func Reverse(items []int) {
	if len(items) == 0 {
		return
	}

	left, right := 0, len(items)-1

	for left < right {
		items[left], items[right] = items[right], items[left]
		left++
		right--
	}
}

func main() {
	users := []string{"u1", "u2", "u3", "u4", "u5", "u6", "u7", "u8", "u9", "u10"}
	fmt.Println(Chunk(users, 3))

	numbers := []int{5, 4, 3, 2, 1}
	Reverse(numbers)
	fmt.Println(numbers)
}
