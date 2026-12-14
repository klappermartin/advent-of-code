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

	nSteps := 100

	quadrantSums := [4]int{0, 0, 0 ,0}
	result := 1

	gridSize := []int{101, 103}
	if flag.Arg(0) == "test.txt" || flag.Arg(0) == "test2.txt"{
		gridSize = []int{7, 11}
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {

		lineStrings :=  strings.Fields(scanner.Text())
		posInfo, moveInfo := strings.Split(lineStrings[0], "=")[1], strings.Split(lineStrings[1], "=")[1]
		posX, _ := strconv.Atoi(strings.Split(posInfo, ",")[0])
		posY, _ :=  strconv.Atoi(strings.Split(posInfo, ",")[1])
		moveX, _ := strconv.Atoi(strings.Split(moveInfo, ",")[0])
		moveY, _ := strconv.Atoi(strings.Split(moveInfo, ",")[1])

		// move each robots 100 times
		finalX := (posX + (moveX + gridSize[0]) * nSteps) % gridSize[0]
		finalY := (posY + (moveY + gridSize[1]) * nSteps) % gridSize[1]

		// directly ignore robots on the quadrant splitting line
		if finalX == gridSize[0] / 2 || finalY == gridSize[1] / 2 {
			continue
		}

		isLeft := finalX < gridSize[0] / 2
		isTop := finalY < gridSize[1] / 2

		if isLeft && isTop {
			quadrantSums[0]++
		} else if isLeft && !isTop {
			quadrantSums[1]++
		} else if !isLeft && isTop {
			quadrantSums[2]++
		} else {
			quadrantSums[3]++
		}
	}

	for _, quad := range quadrantSums {
		result *= quad
	}

	fmt.Println(result)
}

// TODO: Implement Part 2 here.
