package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func canBuildTarget(target int64, numbers []int64, current int64, i int, part2 *bool) bool {
	if i == len(numbers) {
		return current == target
	}

	nextNum := numbers[i]

	if canBuildTarget(target, numbers, current * nextNum, i + 1, part2) {
		return true
	}

	if canBuildTarget(target, numbers, current + nextNum, i + 1, part2) {
		return true
	}

	if *part2 {
		concat := strconv.FormatInt(current, 10) + strconv.FormatInt(nextNum, 10)
		concatNum, _ := strconv.ParseInt(concat, 10, 64)
		return canBuildTarget(target, numbers, concatNum, i + 1, part2)
	}
	return false
}

func main() {
	part2 := flag.Bool("part2", false, "Part 1 or 2")
	flag.Parse()

	if len(flag.Args()) < 1 {
		log.Fatal("Please provide a file path")
	}

  file, err := os.Open(flag.Arg(0))
  if err != nil {
    log.Fatal("Error reading file")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var result int64 = 0
  for scanner.Scan() {

		text := strings.Split(scanner.Text(), ":")
		target, _ := strconv.ParseInt(text[0], 10, 64)

		numbers := []int64{}
		for _, num := range strings.Fields(text[1]) {
			converted, _ := strconv.ParseInt(num, 10, 64)
			numbers = append(numbers, converted)
		}

		if canBuildTarget(target, numbers, numbers[0], 1, part2) {
			result += target
		}
	}
	fmt.Println(result)
}
