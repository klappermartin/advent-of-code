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
	numStrings := strings.Split(input, "")

	// convert all strings to int64
	numbers := make([]int, len(numStrings))
	for i, str := range numStrings {
		num, _ := strconv.Atoi(str)
		numbers[i] = num
	}

	lastToFill := 0
	fileId := 0
	fillNumsP1 := []int{}
	fillNumsP2 := [][2]string{}
	res := []int{}
	empties := [][2]int{}

	// prepare result string for filling from the back
	for i, num := range numbers {
		isFileNumber := (i % 2 == 0)

		if isFileNumber {
			if *part2 {
				var newNum strings.Builder
				for j := 0; j < num; j++ {
					newNum.WriteString(strconv.Itoa(fileId))
				}
				fmt.Println("appending new num", newNum.String(), "fileId", fileId)
				fillNumsP2 = append(fillNumsP2, [2]string{newNum.String(), strconv.Itoa(fileId)})
			}

			for count := 0; count < num; count++ {
				if !*part2 {
					fillNumsP1 = append(fillNumsP1, fileId)
				}
				res = append(res, fileId)
				lastToFill++
			}
			fileId++
		} else {
			if *part2 {
				empties = append(empties, [2]int{lastToFill, num})
			}
			for count := 0; count < num; count++ {
				if !*part2{
					empties = append(empties, [2]int{lastToFill, num})
				}
				res = append(res, -1)
				lastToFill++
			}
		}
	}

	fillIdx := 0
	if *part2 {
		for i := 0; i < len(empties); i++ {
 			fillIdx = 0

			emptyStartIndex := empties[i][0]
			emptySize := empties[i][1]

			// Then always start from first gap that is found -> need to update the gaps / replace them!
			for emptySize > 0 && fillIdx < len(fillNumsP2) {
				fillCandidateIdx := len(fillNumsP2) - 1 - fillIdx
				fillCandidate := fillNumsP2[fillCandidateIdx]
				fillSize := len(fillCandidate[0])

				if emptySize >= fillSize {
					for j := 0; j < fillSize; j++ {
						res[emptyStartIndex] = int(fillCandidate[0][j] - '0')
						emptyStartIndex++
						emptySize--
					}
					// after filling, remove this candidate from candidates
					fillNumsP2 = append(fillNumsP2[:fillCandidateIdx], fillNumsP2[fillCandidateIdx+1:]...)

					fmt.Println("removed", fillCandidate, fillNumsP2, res)

					splitAt := len(fillCandidate[1])
					removals := []int{}
					for o := 0; o < len(fillCandidate[0]); o+=splitAt {
						end := o + splitAt
						if end > len(fillCandidate[0]) {
							end = len(fillCandidate[0])
						}
						new, _ := strconv.Atoi(fillCandidate[0][o:end])
						removals = append(removals, new)
					}

					removalCount := 0
					for i := 0; i < len(removals); i++ {
						for j:= len(res) - 1 ; j >= 0; j-- {
							if res[j] == removals[i] && removalCount < len(removals) {
								removalCount++
								res = append(res[:j], res[j+1:]...)
							}
						}
					}
				} else {
					fillIdx++
				}
			}
		}
		} else {
		for i := 0; i < lastToFill; i++ {
			if res[i] == -1 {
				res[i] = fillNumsP1[len(fillNumsP1) - 1 - fillIdx]
				fillIdx++
			}
		}
	}

	// if part2, replace all -1 with 0
	if *part2 {
		for i := 0; i < len(res); i++ {
			if res[i] == -1 {
				res[i] = 0
			}
		}
	}

	result := 0
	for i, num := range res {
		if i < (len(res) - fillIdx) {
			result += (i * num)
		}
	}
	fmt.Println("res", res)
	fmt.Println("checksum", result)
}
// TODO: Implement Part 2 here.
