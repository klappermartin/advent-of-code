package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
)

func main() {
	part2 := flag.Bool("part2", false, "Part 1 or 2")
	flag.Parse()
	if len(flag.Args()) < 1 {
		log.Fatal("Please provide a file path")
		os.Exit(1)
	}

	content, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
		os.Exit(1)
	}

	result := 0
	fileContent := string(content)
	// TODO: Parse without regex, remove this mess

	if (*part2) {
		// Clean up this mess
		fileContent := "do()" + fileContent
		mulMatchIndeces := regexp.MustCompile(`mul\(\d*,\d*\)`).FindAllStringIndex(fileContent, -1)
		instructionMatchIndeces := regexp.MustCompile(`do\(\)|don't\(\)`).FindAllStringIndex(fileContent, -1)

		for i := 0; i < len(instructionMatchIndeces); i++ {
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
				num1, _ := strconv.Atoi(numbers[0])
				num2, _ := strconv.Atoi(numbers[1])
				result += num1 * num2
			}
		}
	} else {
		matches := regexp.MustCompile(`mul\((\d+),(\d+)\)`).FindAllSubmatch(content, -1)

		for _, match := range matches {
			num1, _ := strconv.Atoi(string(match[1]))
			num2, _ := strconv.Atoi(string(match[2]))
			result += num1 * num2
		}
	}

	fmt.Println(result)
}
