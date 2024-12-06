package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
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
			before, _ := strconv.Atoi(split[0])
			after, _ := strconv.Atoi(split[1])

			if (rules[after] == nil) {
				rules[after] = make([]int, 0)
			}
			rules[after] = append(rules[after], before)
		} else {
			split := strings.Split(scanner.Text(), ",")
			update := make([]int, len(split))
			for i, s := range split {
				update[i], _ = strconv.Atoi(s)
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
			if !*part2 {
				result += update[len(update)/2]
			}
		} else {
			if *part2 {
				slices.SortFunc(update, func(i int, j int) int {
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
