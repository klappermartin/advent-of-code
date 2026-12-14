//go:build ignore

package main

import (
	"aoc2024/internal/aoc"
	"fmt"
	"io"
	"log"
	"regexp"
	"strconv"
)

func main() { aoc.Run(solve) }

func solve(file io.Reader, part2 bool) {
	content, err := io.ReadAll(file)
	if err != nil {
		log.Fatal(err)
	}
	result := 0
	fileContent := string(content)

	if part2 {
		// Clean up this mess
		fileContent = "do()" + fileContent
		mulMatchIndeces := regexp.MustCompile(`mul\(\d*,\d*\)`).FindAllStringIndex(fileContent, -1)
		instructionMatchIndeces := regexp.MustCompile(`do\(\)|don't\(\)`).FindAllStringIndex(fileContent, -1)

		for i := range instructionMatchIndeces {
			currentInstructionIndeces := instructionMatchIndeces[i]

			nextInstructionIndeces := []int{len(fileContent) - 1, len(fileContent) - 1}
			if i < (len(instructionMatchIndeces) - 1) {
				nextInstructionIndeces = instructionMatchIndeces[i+1]
			}

			multRange := []int{currentInstructionIndeces[1], nextInstructionIndeces[0]}
			keepThisRange := fileContent[currentInstructionIndeces[0]:currentInstructionIndeces[1]] == "do()"

			rangeMatches := []string{}
			for _, match := range mulMatchIndeces {
				if (match[0] >= multRange[0] && match[1] <= multRange[1]) && keepThisRange {
					rangeMatches = append(rangeMatches, fileContent[match[0]:match[1]])
				}
			}

			for _, match := range rangeMatches {
				numbers := regexp.MustCompile(`\d+`).FindAllString(match, -1)
				num1 := aoc.Must(strconv.Atoi(numbers[0]))
				num2 := aoc.Must(strconv.Atoi(numbers[1]))
				result += num1 * num2
			}
		}
	} else {
		matches := regexp.MustCompile(`mul\((\d+),(\d+)\)`).FindAllSubmatch(content, -1)

		for _, match := range matches {
			num1 := aoc.Must(strconv.Atoi(string(match[1])))
			num2 := aoc.Must(strconv.Atoi(string(match[2])))
			result += num1 * num2
		}
	}

	fmt.Println(result)
}
