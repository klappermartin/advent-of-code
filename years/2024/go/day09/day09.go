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

func reverse(s string) string {
	runes := []rune(s)

	for i, j := 0, len(runes)-1; i < j; i, j = i+1, j-1 {
		runes[i], runes[j] = runes[j], runes[i]
	}

	return string(runes)
}

func main() {

	// part2 := flag.Bool("part2", false, "Part 1 or 2")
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
	var fillNums strings.Builder
	var res strings.Builder

	// prepare result string for filling from the back
	for i, repeatCount := range numbers {
		isFileNumber := (i % 2 == 0)

		if repeatCount == 0 {
			lastToFill = res.Len()
		}

		// TODO: ??? how the fuck to handle multi-digit
		if isFileNumber {
			numI := strconv.Itoa(i / 2)
			if len(numI) < repeatCount {
			for len(numI) < repeatCount {
				numI += strconv.Itoa(i / 2)
			}
			numI = numI[:repeatCount]
			} else {
				numI = numI[:repeatCount]
			}
			res.WriteString(numI)
			fillNums.WriteString(reverse(numI))
		} else {
			for j := 0; j < repeatCount; j++ {
				res.WriteString(".")
			}
		}
	}

	content := res.String()
	fillContent := fillNums.String()
	bytes := []byte(content)

	// for each position - if it is a dot, fill with last item from stack and pop that one
	fillCount := 0
	for i := 0; i < lastToFill; i++ {
		if bytes[i] == '.' {
			bytes[i] = fillContent[len(fillContent) - 1 - fillCount]
			fillCount++
		}
	}

	res.Reset()
	res.Write(bytes)

	resultString := res.String()
	result := int64(0)
	for i := 0; i < (len(resultString) - fillCount); i++ {
		num, _ := strconv.ParseInt(string(resultString[i]), 10, 64)
		result += (int64(i) * num)
	}

	fmt.Println(result)

}
