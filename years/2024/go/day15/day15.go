package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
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

	scanner := bufio.NewScanner(file)

	isGrid := true
	grid := [][]string{}
	steps := []string{}
	pos := [2]int{}

	rowCount := 0
	for scanner.Scan() {

		if scanner.Text() == "" {
			isGrid = false
			continue
		}

		if isGrid {
			row := []string{}
			for i, character := range strings.Split(scanner.Text(), "") {

				if character == "@" {
					pos = [2]int{rowCount, i}
					character = "."
				}

				row = append(row, character)
			}
			grid = append(grid, row)
			rowCount++
		} else {
			steps = append(steps, strings.Split(scanner.Text(), "")...)
		}
	}

	// for each step, check the direcoitn and if there is space between next # and the boxes
	for i := 0; i < len(steps); i++ {
		step := steps[i]

		direction := [2]int{0, 1}

		if step == "<" {
			direction = [2]int{0, -1}
		} else if step == "^" {
			direction = [2]int{-1, 0}
		}	else if step == "v" {
			direction = [2]int{1, 0}
		}

		// if the move is not valid (wall hit, do nothing)
		nextPos := [2]int{pos[0] + direction[0], pos[1] + direction[1]}
		nextVal := grid[nextPos[0]][nextPos[1]]
		if nextVal == "#" {
			continue
		}

		// if there is no box in front, just move there
		if nextVal == "." {
			pos = nextPos
			continue
		}

		// if there is a box, check get the next empty spot in the same direciton
		if nextVal == "O" {

			// while the next value is not empty, continue down the path
			for nextVal != "." {
				nextPos = [2]int{nextPos[0] + direction[0], nextPos[1] + direction[1]}
				nextVal = grid[nextPos[0]][nextPos[1]]

				// if there is a # found (no gap to do anything), just skip
				if nextVal == "#" {
					break
				}
			}

			if nextVal == "#" {
				continue
			}

			// push boxes by putting the one directly in front into the gap, then move
			grid[nextPos[0]][nextPos[1]] = "O"
			nextStart := [2]int{pos[0] + direction[0], pos[1] + direction[1]}
			grid[nextStart[0]][nextStart[1]] = "."
			grid[pos[0]][pos[1]] = "."
			pos = nextStart
		}
	}

	result := 0
	for i := 0; i < len(grid[0]); i++ {
		for j := 0; j < len(grid[1]); j++ {
			if grid[i][j] == "O" {
				result += 100 * i + j
			}
		}
	}
	fmt.Println(result)
}

// TODO: Implement Part 2 here.
