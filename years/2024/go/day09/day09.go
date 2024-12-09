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
	for i, num := range numbers {
		isFileNumber := (i % 2 == 0)

		if num == 0 {
			lastToFill = res.Len()
		}

		for numCount := 0; numCount < num; numCount++ {
			writeString := fmt.Sprintf("%d", i / 2)

			if isFileNumber {
				// write even numbers to result and to fill numbers
				res.WriteString(writeString)
				fillNums.WriteString(writeString)
			} else {
				// don't use odd indexes as fill numbers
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
	result := 0
	for i := 0; i < (len(resultString) - fillCount); i++ {
		num, _ := strconv.Atoi(string(resultString[i]))
		result += (i * num)
	}

	fmt.Println(result)

}
