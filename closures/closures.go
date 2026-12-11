package main

import "fmt"

// functions are values in go, they have types

// closure -> a function + the outer variables it captures and remembers
// if the inner function uses a var, Go keeps that var alive in memory (on the heap) for as long as that returned function exists

func Accumulator() func(int) int {
	i := 0
	return func(v int) int {
		i += v
		return i
	}
}

func StepCounter(start, step int) func() int {
	return func () int {
		start += step
		return start
	}
}

func MakeCounter() (inc func() int, reset func()) {
	counter := 0

	inc = func() int {
		counter++
		return counter
	}

	reset = func() {
		counter = 0
	}

	return inc, reset
}

func main() {
	add := Accumulator()

	fmt.Println(add(5))                            
    fmt.Println(add(10))                                
    fmt.Println(add(-3))

	fmt.Println()

	c := StepCounter(10, 5)
	fmt.Println(c())
	fmt.Println(c())
	fmt.Println(c())
}
