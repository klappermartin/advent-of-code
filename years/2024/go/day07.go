//go:build ignore

package main

import (
	"aoc2024/internal/aoc"
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func canBuildTarget(target int64, numbers []int64, current int64, i int, part2 bool) bool {
	if i == len(numbers) {
		return current == target
	}

	nextNum := numbers[i]

	if canBuildTarget(target, numbers, current*nextNum, i+1, part2) {
		return true
	}

	if canBuildTarget(target, numbers, current+nextNum, i+1, part2) {
		return true
	}

	if part2 {
		concat := strconv.FormatInt(current, 10) + strconv.FormatInt(nextNum, 10)
		concatNum, err := strconv.ParseInt(concat, 10, 64)
		return err == nil && canBuildTarget(target, numbers, concatNum, i+1, part2)
	}
	return false
}

func main() { aoc.Run(solve) }

func solve(file io.Reader, part2 bool) {
	scanner := bufio.NewScanner(file)
	var result int64 = 0
	for scanner.Scan() {

		text := strings.Split(scanner.Text(), ":")
		target := aoc.Must(strconv.ParseInt(text[0], 10, 64))

		numbers := []int64{}
		for _, num := range strings.Fields(text[1]) {
			converted := aoc.Must(strconv.ParseInt(num, 10, 64))
			numbers = append(numbers, converted)
		}

		if canBuildTarget(target, numbers, numbers[0], 1, part2) {
			result += target
		}
	}
	fmt.Println(result)
}
