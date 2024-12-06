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
	part2 := flag.Bool("part2", false, "Part 1 or 2")
	test := flag.Bool("test", false, "Test")
	flag.Parse()

	if len(flag.Args()) < 1 {
		log.Fatal("Please provide a file path")
	}

	gridSize := 130
	if (*test) {
		gridSize = 10
	}

	file, err := os.Open(flag.Arg(0))
	if err != nil {
		log.Fatal("Error reading file")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	grid := make([][]int, gridSize)
	x, y, dir := 0, 0, 0
	row := 0
	for scanner.Scan() {
		text := strings.Split(scanner.Text(), "")
		for col, c := range text {
			if (c == "v") {
				x, y, dir = row, col, 0
			} else if (c == "^") {
				x, y, dir = row, col, 1
			} else if (c == "<") {
				x, y, dir = row, col, 2
			} else if (c == ">") {
				x, y, dir = row, col, 3
			}

			if (c == "#") {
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
			if x == gridSize - 1 {
				return false
			}
		case 1:
			if x == 0 {
				return false
			}
		case 2 :
			if y == 0 {
				return false
			}
		case 3:
			if y == gridSize - 1 {
				return false
			}
		}
		return true
	}

	moveGuard :=func () {
		grid[x][y] = 2 // X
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
			if (grid[x+1][y] == 1) {
				dir = 2
			}
		case 1:
			if (grid[x-1][y] == 1) {
				dir = 3
			}
		case 2:
			if (grid[x][y-1] == 1) {
				dir = 1
			}
		case 3:
			if (grid[x][y+1] == 1) {
				dir = 0
			}
		}
	}

	if !*part2 {
		for nextPosInGrid() {
			determineDirection()
			moveGuard()
		}
		result := 0
		for _, row := range grid {
			for _, cell := range row {
				if (cell == 2) {
					result++
				}
			}
		}
		fmt.Println(result + 1)
	} else {
		originalX, originalY, originalDir := x, y, dir
		ogGrid := make([][]int, gridSize)
		copy(ogGrid, grid)
		result := 0
		for i := 0; i < gridSize; i++ {
			for j := 0; j < gridSize; j++ {
				copy(grid, ogGrid)

				if (grid[i][j] == 0 && (i != x && j != y)) {
					grid[i][j] = 1
					fmt.Println("put obstacle at", i, j)
				} else {
					continue
				}

				seen:= [][3]int{}

				for nextPosInGrid() {
					exitFlag := false
					determineDirection()

					for _, s := range seen {
						if (s[0] == x && s[1] == y && s[2] == dir) {
							fmt.Println("found loop", x, y, dir, i, j)
							result += 1
							exitFlag = true
							break
						}
					}

					if exitFlag {
						break
					}

					seen = append(seen, [3]int{x, y, dir})
					moveGuard()

				}

				x, y, dir = originalX, originalY, originalDir
			}
		}
		fmt.Println(result)
	}
}
