//go:build ignore

package main

import (
	"aoc/runners/go/aoc"
	"bufio"
	"io"
	"sort"
	"strconv"
	"strings"
)

func main() { aoc.Run(solve) }

func solve(file io.Reader, part2 bool) int {
	leftList := []int{}
	rightList := []int{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		split := strings.Fields(scanner.Text())
		leftList = append(leftList, aoc.Must(strconv.Atoi(split[0])))
		rightList = append(rightList, aoc.Must(strconv.Atoi(split[1])))
	}

	if part2 {
		counts := make(map[int]int)
		for _, right := range rightList {
			counts[right]++
		}
		sum := 0
		for _, left := range leftList {
			sum += left * counts[left]
		}
		return sum
	}

	// sort both lists in ascending order
	sort.Ints(leftList)
	sort.Ints(rightList)

	sum := 0
	for i := range leftList {
		compLeft := leftList[i]
		compRight := rightList[i]

		if compLeft > compRight {
			sum += (compLeft - compRight)
		} else {
			sum += (compRight - compLeft)
		}
	}

	return sum
}
