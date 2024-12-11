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

type KnownLength struct {
	rock int
	blinks int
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

	knownResults := map[KnownLength]int{}
	maxBlinks := 25
	if *part2 {
		maxBlinks = 75
	}


	// for each rocks, determine the length of the resulting rocks slice after n blinks
	// cache the length of the resulting rocks slice for each rock and number of blinks
	// to avoid recalculating the same values multiple times
	var findLengthAfterNBlinks func(int, int) int
	findLengthAfterNBlinks = func(rock int, nBlinks int) int {
		candidate := KnownLength{rock, nBlinks}

		// return known result if it exists
		if res, ok := knownResults[candidate]; ok {
			return res
		}

		var resultingLength int

		if nBlinks == 0 {
			// when there are no more blink (changes to go through), return the length of the rock
			resultingLength = 1
		} else if rock == 0 {
			// if the rock is a 0, turn into a one and call again
			resultingLength = findLengthAfterNBlinks(1, nBlinks-1)
		} else {
			rockString := strconv.Itoa(rock)
			nDigits := len(rockString)
			if nDigits % 2 == 0 {
				// if the rock has an even number of digits, split it in two
				middle := nDigits / 2
				firstPart, _ := strconv.Atoi(rockString[:middle])
				secondPart, _ := strconv.Atoi(rockString[middle:])

				// call again for each part and sum the results
				resultingLength = findLengthAfterNBlinks(firstPart, nBlinks-1) + findLengthAfterNBlinks(secondPart, nBlinks-1)
			} else {
				// if odd number of digits, multiply by 2024 and call again
				resultingLength = findLengthAfterNBlinks(rock * 2024, nBlinks-1)
			}
		}

		knownResults[candidate] = resultingLength
		return resultingLength
	}

	// for each rock, determine length of the resulting rocks slice
	totalLengthAfterSteps := 0
	for _, rock := range rocks {
		totalLengthAfterSteps += findLengthAfterNBlinks(rock, maxBlinks)
	}
	fmt.Println("Cached a total of", len(knownResults), "results")
	fmt.Println(totalLengthAfterSteps)
}
