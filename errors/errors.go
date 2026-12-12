package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("snippet not found")

type ValidationError struct {
	Field, Message string
}

func (v *ValidationError) Error() string {
	return fmt.Sprintf("%s: %s", v.Field, v.Message)
}

func CreateSnippet(title, code string) error {
	if title == "" {
		return &ValidationError{Field: "title", Message: "cannot be empty"}
	}

	if code == "" {
		return &ValidationError{Field: "code", Message: "cannot be empty"}
	}

	return nil
}

func GetSnippet(id int) (string, error) {
	if id <= 0 {
		return "", fmt.Errorf("get snippet %d: %w", id, ErrNotFound)
	}

	return fmt.Sprintf("snippet-%d", id), nil
}


func handleError(err error) {
	if err == nil {
		return
	}

	var valErr *ValidationError
	switch {
	case errors.Is(err, ErrNotFound):
		fmt.Println("404:", err)
	case errors.As(err, &valErr):
		fmt.Printf("400 (%s): %s\n", valErr.Field, valErr.Message)
	default:
		fmt.Println("500:", err)
	}
}

func RunJob(shouldFail bool) error {
	fmt.Println("open connection")
	defer fmt.Println("close connection")

	fmt.Println("start tx")
	defer fmt.Println("rollback/end tx")

	if shouldFail {
		return errors.New("query failed")
	}

	fmt.Println("commit tx")
	return nil
}

func main() {
	handleError(CreateSnippet("", "fmt.Println()"))
	_, err := GetSnippet(-1)
	handleError(err)
	handleError(errors.New("db connection lost"))

	fmt.Println()
	fmt.Println("RunJob(true) err:", RunJob(true))
	fmt.Println()
	fmt.Println("RunJob(false) err:", RunJob(false))
}