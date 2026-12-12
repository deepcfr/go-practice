package main

import "fmt"

func Swap(a, b *int) {
	*b, *a = *a, *b
}

func SafeInc(n *int) {
	if n == nil {
		return
	}

	*n++
}

func ApplyBonus(score *int, bonus int) bool {
	if score == nil || bonus <= 0 {
		return false
	}

	*score += bonus
	return true
}

func main() {
	x, y := 13, 6
	Swap(&x, &y)
	fmt.Println(x, " ", y)

	p := 11
	SafeInc(&p)
	fmt.Println(p)

	SafeInc(nil)
}