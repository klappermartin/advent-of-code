//go:build ignore

package main

import (
	"aoc2024/internal/aoc"
	"bufio"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

func main() { aoc.Run(solve) }

func solve(file io.Reader, part2 bool) {
	parseRules := true
	rules := make(map[int][]int)
	updates := [][]int{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {

		if scanner.Text() == "" {
			parseRules = false
			continue
		}

		if parseRules {
			split := strings.Split(scanner.Text(), "|")
			before := aoc.Must(strconv.Atoi(split[0]))
			after := aoc.Must(strconv.Atoi(split[1]))

			if rules[after] == nil {
				rules[after] = make([]int, 0)
			}
			rules[after] = append(rules[after], before)
		} else {
			split := strings.Split(scanner.Text(), ",")
			update := make([]int, len(split))
			for i, s := range split {
				update[i] = aoc.Must(strconv.Atoi(s))
			}
			updates = append(updates, update)
		}
	}

	result := 0
	for _, update := range updates {
		isValid := true
		for i := len(update) - 1; i >= 0; i-- {

			if !isValid {
				break
			}

			for _, rule := range rules[update[i]] {
				// invalid if number that should combe before is found after update[i]
				if slices.Contains(update[i+1:], rule) {
					isValid = false
					break
				}
			}
		}

		if isValid {
			if !part2 {
				result += update[len(update)/2]
			}
		} else {
			if part2 {
				slices.SortFunc(update, func(i, j int) int {
					if slices.Contains(rules[j], i) {
						return -1
					} else if rules[j] == nil {
						return 0
					} else {
						return 1
					}
				})
				result += update[len(update)/2]
			}
		}
	}

	fmt.Println(result)
}
