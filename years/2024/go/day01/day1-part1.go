package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// 1. Parse input file split at newline and insert into array

  file, err := os.Open("input.txt")

  if err != nil {
    fmt.Println("Error reading file")
    return
  }

	leftList := []int{}
	rightList := []int{}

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
		rightList = append(rightList, rightAppend)

	}

	// sort both lists in ascending order
  sort.Ints(leftList)
  sort.Ints(rightList)

	sum := 0
	for i := 0; i < len(leftList); i++ {
		compLeft := leftList[i]
		compRight := rightList[i]

    if compLeft > compRight {
      sum += (compLeft - compRight)
    } else {
      sum += (compRight - compLeft)
    }
	}

	fmt.Println(sum)
}
