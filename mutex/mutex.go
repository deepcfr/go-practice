package main

import (
	"fmt"
	"sync"
)

type SafeCounter struct {
	mu   sync.RWMutex
	hits map[string]int
}

func NewSafeCounter() *SafeCounter {
	return &SafeCounter{
		hits: make(map[string]int),
	}
}

func (s *SafeCounter) Hit(path string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.hits[path]++
}

func (s *SafeCounter) Count(path string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.hits[path]
}

func main() {
	counter := NewSafeCounter()
	wg := sync.WaitGroup{}

	for range 50 {
		wg.Go(func() {
			for range 100 {
				counter.Hit("/health")
			}
		})
	}

	wg.Wait()
	fmt.Println("/health hits: ", counter.Count("/health"))
}
