package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

// recursively find the amount of ways a target can be built
// keep track of known patterns for speed
func canBuildTowelPatternCount(availableTowels []string, targetTowel string, alreadyBuiltTowels map[string]int) int {

	// already know how to build this one
	if existing, ok := alreadyBuiltTowels[targetTowel]; ok {
		return existing
	}

	waysToBuildTarget := 0

	// remaining length is 0 ? towel is complete
	if len(targetTowel) == 0 {
		waysToBuildTarget += 1
	}

	// otherwise, for each available towel, check if it can be used for this part of the towel
	// then call self again with the rest of the towel
	for i := range availableTowels {
		if strings.HasPrefix(targetTowel, availableTowels[i]) {
			waysToBuildTarget += canBuildTowelPatternCount(availableTowels, targetTowel[len(availableTowels[i]):], alreadyBuiltTowels)
		}
	}

	// if there is no match for any towel, or we looked at all the combinations, set this as known result adn return
	alreadyBuiltTowels[targetTowel] = waysToBuildTarget
	return waysToBuildTarget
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

	towels := []string{}
	targetTowels := []string{}

	scanner := bufio.NewScanner(file)
	rowCount := 0
	for scanner.Scan() {

		if rowCount == 1 {
			rowCount++
			continue
		}

		if rowCount == 0 {
			existingTowels := strings.Split(scanner.Text(), ", ")
			towels = append(towels, existingTowels...)
		} else {
			targetTowels = append(targetTowels, scanner.Text())
		}
		rowCount++
	}

	result := 0
	for i := range targetTowels {
		towel := targetTowels[i]
		waysToBuildTarget := canBuildTowelPatternCount(towels, towel, map[string]int{})

		if *part2 {
			result += waysToBuildTarget
		} else {
			if waysToBuildTarget > 0 {
				result += 1
			}
		}
	}

	fmt.Println(result)
}
