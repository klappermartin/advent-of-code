package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
  file, err := os.Open("input.txt")

  if err != nil {
    fmt.Println("Error reading file")
    return
  }

	leftList := []int{}
	rightMap := map[string]int{}

	scanner := bufio.NewScanner(file)
  for scanner.Scan() {
		split := strings.Fields(scanner.Text())
		leftAppend, errLeft := strconv.Atoi(split[0])
		rightAppend, errRight := strconv.Atoi(split[1])

    if errLeft != nil || errRight != nil {
      fmt.Println("Error converting string to int")
      return
    }

		leftList = append(leftList, leftAppend)

		val, ok := rightMap[split[1]]

		if ok {
			rightMap[strconv.Itoa(rightAppend)] = val + 1
		} else {
			rightMap[strconv.Itoa(rightAppend)] = 1
		}
	}

	sum := 0
	for i := 0; i < len(leftList); i++ {
		compLeft := leftList[i]
		countRight, ok := rightMap[strconv.Itoa(compLeft)]

		if ok {
			sum += countRight * compLeft
		}
	}

	fmt.Println(sum)
}
