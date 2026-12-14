package aoc

import (
	"bytes"
	"io"
	"log"
	"os"
)

func Sample() bool { return os.Getenv("AOC_SAMPLE") == "1" }

func Run(solve func(io.Reader, bool)) {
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
		solve(bytes.NewReader(input), false)
	}
	if part != "1" {
		solve(bytes.NewReader(input), true)
	}
}
