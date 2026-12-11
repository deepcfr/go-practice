package main

import "fmt"

// map value is a pointer to go's internal hash-table
// passing a map to a func and mutating it always mutates the callers map

func CountWords(words []string) map[string]int {
	m := make(map[string]int)

	for _, val := range words {
		m[val]++
	}

	return m
}

func Unique(words []string) []string {
	seen := make(map[string]bool)
	ans := make([]string, 0, len(words))

	for _, val := range words {
		if !seen[val] {
			ans = append(ans, val)
			seen[val] = true
		}
	}

	return ans
}

func GroupByFirstLetter(words []string) map[string][]string {
	ans := make(map[string][]string)

	for _, val := range words {
		if val == "" {
			continue
		}

		runes := []rune(val)
		key := string(runes[0])

		ans[key] = append(ans[key], val)

	}

	return ans
}

func main() {
	langs := []string{"go", "rust", "c", "go", "go", "rust"}
	fmt.Println(CountWords(langs))

	chars := []string{"b", "a", "b", "c", "a"}
	fmt.Println(Unique(chars))

	s := []string{"go", "git", "map", "make", ""}
	fmt.Println(GroupByFirstLetter(s))
}
