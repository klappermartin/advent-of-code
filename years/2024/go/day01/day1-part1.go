package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"sort"
	"strconv"
	"strings"

	"aoc2024/internal/aoc"
)

func main() { aoc.Run(solve) }

func solve(file io.Reader, part2 bool) {
	if part2 {
		solvePart2(file)
		return
	}
	leftList := []int{}
	rightList := []int{}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		split := strings.Fields(scanner.Text())
		leftAppend, errLeft := strconv.Atoi(split[0])
		rightAppend, errRight := strconv.Atoi(split[1])

		if errLeft != nil || errRight != nil {
			log.Fatal("Error converting string to int")
			return
		}

		leftList = append(leftList, leftAppend)
		rightList = append(rightList, rightAppend)

	}

	// sort both lists in ascending order
	sort.Ints(leftList)
	sort.Ints(rightList)

	sum := 0
	for i := 0; i < len(leftList); i++ {
		compLeft := leftList[i]
		compRight := rightList[i]

		if compLeft > compRight {
			sum += (compLeft - compRight)
		} else {
			sum += (compRight - compLeft)
		}
	}

	fmt.Println(sum)
}
