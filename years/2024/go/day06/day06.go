package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"strings"

	"aoc2024/internal/aoc"
)

func main() { aoc.Run(solve) }

func solve(file io.Reader, part2 bool) {
	if part2 {
		log.Fatal("part 2 is not implemented")
	}
	gridSize := 130
	if aoc.Sample() {
		gridSize = 10
	}

	scanner := bufio.NewScanner(file)

	grid := make([][]int, gridSize)
	x, y, dir := 0, 0, 0
	row := 0
	for scanner.Scan() {
		text := strings.Split(scanner.Text(), "")
		for col, c := range text {
			if c == "v" {
				x, y, dir = row, col, 0
			} else if c == "^" {
				x, y, dir = row, col, 1
			} else if c == "<" {
				x, y, dir = row, col, 2
			} else if c == ">" {
				x, y, dir = row, col, 3
			}

			if c == "#" {
				grid[row] = append(grid[row], 1)
			} else {
				grid[row] = append(grid[row], 0)
			}
		}
		row++
	}

	nextPosInGrid := func() bool {
		switch dir {
		case 0:
			if x == gridSize-1 {
				return false
			}
		case 1:
			if x == 0 {
				return false
			}
		case 2:
			if y == 0 {
				return false
			}
		case 3:
			if y == gridSize-1 {
				return false
			}
		}
		return true
	}

	moveGuard := func() {

		switch dir {
		case 0:
			x++
		case 1:
			x--
		case 2:
			y--
		case 3:
			y++
		}
	}

	determineDirection := func() {
		switch dir {
		case 0:
			if grid[x+1][y] == 1 {
				dir = 2
			}
		case 1:
			if grid[x-1][y] == 1 {
				dir = 3
			}
		case 2:
			if grid[x][y-1] == 1 {
				dir = 1
			}
		case 3:
			if grid[x][y+1] == 1 {
				dir = 0
			}
		}
	}

	for nextPosInGrid() {
		determineDirection()
		moveGuard()
	}
	result := 0

	for _, row := range grid {
		for _, cell := range row {
			if cell == 2 {
				result++
			}
		}
	}
	fmt.Println(result + 1)
}
