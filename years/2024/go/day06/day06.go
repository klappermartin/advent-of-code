package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

type seenPos map[[3]int]struct{}
func(p seenPos) add(pos [3]int) {
	p[pos] = struct{}{}
}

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

	originalGrid := make([][]int, gridSize)
	copy(originalGrid, grid)

	for nextPosInGrid() {
		determineDirection()
		moveGuard()
	}
	result := 0

	if !*part2 {
		for _, row := range grid {
			for _, cell := range row {
				if (cell == 2) {
					result++
				}
			}
		}
		fmt.Println(result + 1)
	} else {
		/*
			TODO: Fix up p2
				1 walk path once
				2 check each step in the path:
				3 if obstacle in front on current direction (i.e. turning right) produces loop -> result += 1
		*/
		positionsToCheck := seenPos{}
		for _, pos := range grid {
			positionsToCheck.add([3]int{pos[0], pos[1], 0})
		}

		// TODO: Clean this bs.
		ogX, ogY, ogDir := x, y, dir

		for nextPosInGrid() {

			current := [3]int{x, y, dir}


		}


		// for nextPosInGrid() {

		// 	for _, positionDirection := range seen {
    //     // matching position has been seen with any direction and not been found to be looping yet
		// 		if  positionDirection[0] == x && positionDirection[1] == y && !slices.Contains(alreadyAddedLoop, positionDirection) {
    //       fmt.Println("found", x, y, dir, "seen", positionDirection)
		// 			switch dir {
    //       // if we are currently going down, check if we previously went right here - then an obstacle would loop us
    //       case 0:
		// 				if positionDirection[2] == 2 {
		// 					result += 1
		// 					alreadyAddedLoop = append(alreadyAddedLoop, positionDirection)
		// 				}
		// 			case 1:
		// 				if positionDirection[2] == 3 {
		// 					result += 1
		// 					alreadyAddedLoop = append(alreadyAddedLoop, positionDirection)
		// 				}
		// 			case 2:
		// 				if positionDirection[2] == 1 {
		// 					result += 1
		// 					alreadyAddedLoop = append(alreadyAddedLoop, positionDirection)
		// 				}
		// 			case 3:
		// 				if positionDirection[2] == 0 {
		// 					result += 1
		// 					alreadyAddedLoop = append(alreadyAddedLoop, positionDirection)
		// 				}
		// 			}
		// 		}
		// 	}

		// 	seen = append(seen, save)

		// 	determineDirection()
		// 	moveGuard()
		// }
		fmt.Println(result)
	}
}


// TODO: Implement Part 2 here.
