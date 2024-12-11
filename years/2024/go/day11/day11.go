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

	scanner := bufio.NewReader(file)

	input, err := scanner.ReadString('\n')
	if err != nil {
		log.Fatal("Can't read line")
	}
	input = strings.TrimSuffix(input, "\n")
	rockStrings := strings.Fields(input)
	rocks := []int{}
	for _, rockStr := range rockStrings {
		rock, _ := strconv.Atoi(rockStr)
		rocks = append(rocks, rock)
	}

	knownResults := map[int][]int{}
	maxBlinks := 25
	if *part2 {
		maxBlinks = 75
	}

	for blinks := 0; blinks < maxBlinks; blinks++ {
		newRocks := []int{}

		// for each rocke, determine the rock and append
		for _, rock := range rocks {

			knownResult, ok := knownResults[rock]
			if ok {
				// use known result if available (could be a split, or just a [1]int)
				newRocks = append(newRocks, knownResult...)
			} else {
				// compute next rock
				if rock == 0 {
					newRocks = append(newRocks, 1)
				} else {
					rockString := strconv.Itoa(rock)
					nDigits := len(rockString)
					if nDigits % 2 == 0 {
						// even number of digits gets split
						middle := nDigits / 2
						firstPart, _ := strconv.Atoi(rockString[:middle])
						secondPart, _ := strconv.Atoi(rockString[middle:])
						newRocks = append(newRocks, firstPart)
						newRocks = append(newRocks, secondPart)

						knownResults[rock] = []int{firstPart, secondPart}

					} else {
						// odd number of digits gets multiplied
						newRock := rock * 2024
						newRocks = append(newRocks, newRock)

						knownResults[rock] = []int{newRock}
					}
				}
			}
		}
		fmt.Println("finished iteration", blinks)
		rocks = newRocks
	}
	fmt.Println(len(rocks))
}
