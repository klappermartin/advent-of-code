//go:build ignore

package main

import (
	"aoc2024/internal/aoc"
	"bufio"
	"fmt"
	"io"
	"log"
	"strconv"
	"strings"
)

func main() { aoc.Run(solve) }

func solve(file io.Reader, part2 bool) {
	if part2 {
		log.Fatal("part 2 is not implemented")
	}

	nSteps := 100

	quadrantSums := [4]int{0, 0, 0, 0}
	result := 1

	gridSize := []int{101, 103}
	if aoc.Sample() {
		gridSize = []int{7, 11}
	}

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {

		lineStrings := strings.Fields(scanner.Text())
		posInfo, moveInfo := strings.Split(lineStrings[0], "=")[1], strings.Split(lineStrings[1], "=")[1]
		posX := aoc.Must(strconv.Atoi(strings.Split(posInfo, ",")[0]))
		posY := aoc.Must(strconv.Atoi(strings.Split(posInfo, ",")[1]))
		moveX := aoc.Must(strconv.Atoi(strings.Split(moveInfo, ",")[0]))
		moveY := aoc.Must(strconv.Atoi(strings.Split(moveInfo, ",")[1]))

		// move each robots 100 times
		finalX := (posX + (moveX+gridSize[0])*nSteps) % gridSize[0]
		finalY := (posY + (moveY+gridSize[1])*nSteps) % gridSize[1]

		// directly ignore robots on the quadrant splitting line
		if finalX == gridSize[0]/2 || finalY == gridSize[1]/2 {
			continue
		}

		isLeft := finalX < gridSize[0]/2
		isTop := finalY < gridSize[1]/2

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
