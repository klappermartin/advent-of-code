// Package aoc provides the shared input and part-selection helpers.
package aoc

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"os"
)

// Must returns a parsed input value or stops on malformed puzzle data.
func Must[T any](value T, err error) T {
	if err != nil {
		log.Fatal(err)
	}
	return value
}

func Sample() bool { return os.Getenv("AOC_SAMPLE") == "1" }

func Run[T any](solve func(io.Reader, bool) T) {
	part := ""
	if len(os.Args) > 1 {
		part = os.Args[1]
		if len(os.Args) != 2 || (part != "1" && part != "2") {
			log.Fatal("expected part 1 or 2")
		}
	}
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	if part != "2" {
		fmt.Println(solve(bytes.NewReader(input), false))
	}
	if part != "1" {
		fmt.Println(solve(bytes.NewReader(input), true))
	}
}
