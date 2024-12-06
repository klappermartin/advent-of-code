package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

// asc = true, desc = false
func isLevelValidPart1(a int, b int, order bool) bool {
	diff := 0
	if order {
		diff = b - a
	} else {
		diff = a - b
	}

	if diff >= 1 && diff <= 3 {
		return true
	} else {
		return false
	}
}

func isReportSafePart1(levels []int) bool {
	order := true

	if levels[1] < levels[0] {
		order = false
	} else if levels[1] == levels[0] {
		return false
	}

	for i := 0; i < len(levels) - 1; i++ {
		current := levels[i]
		next := levels[i+1]
			if !isLevelValidPart1(current, next, order) {
				return false
			}

	}
	return true
}

func isReportSafePart2(levels []int) bool {

	sortedLevels := make([]int, len(levels))
	copy(sortedLevels, levels)
	sort.Ints(sortedLevels)

	descLevels := make([]int, len(levels))
	copy(descLevels, levels)
	sort.Sort(sort.Reverse(sort.IntSlice(descLevels)))

	isSorted := reflect.DeepEqual(sortedLevels, levels) || reflect.DeepEqual(descLevels, levels)

	if !isSorted {
		return false
	}

	for i := 0; i < len(levels) - 1; i++ {
		current := levels[i]
		next := levels[i+1]
		if math.Abs(float64(current - next)) < 1 || math.Abs(float64(current - next)) > 3 {
			return false
		}
	}
	return true
}


func main() {

	part2 := flag.Bool("part2", false, "Part 1 or 2")

	flag.Parse()

	if len(flag.Args()) < 1 {
		log.Fatal("Please provide a file path")
		os.Exit(1)
	}

	file, err := os.Open(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	count := 0
	for scanner.Scan() {

		plainText := scanner.Text()
		split := strings.Split(plainText, " ")

		intArray := make([]int, len(split))
		for i, v := range split {
			intArray[i], _ = strconv.Atoi(v)
		}

		if (*part2) {
			isLineSafe := isReportSafePart2(intArray)
			if (isLineSafe) {
				count++
				continue
			}
			fmt.Println(intArray)
			for i := 0; i < len(intArray); i++ {
				subArray := make([]int, len(intArray)-1)

				copy(subArray, intArray[:i])
				copy(subArray[i:], intArray[i+1:])

				isLineSafe := isReportSafePart2(subArray)
				fmt.Println(subArray, isLineSafe)
				if isLineSafe {
					count++
					break
				}
			}
		} else {
			isLineSafe := isReportSafePart1(intArray)
			if isLineSafe {
				count++
			}
		}

	}

	fmt.Println(count)
}
