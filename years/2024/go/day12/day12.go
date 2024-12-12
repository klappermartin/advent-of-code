package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

type Position struct {
	x int
	y int
}

type seenNode map[Position]struct{}

func(s seenNode) add(node Position) {
	s[node] = struct{}{}
}

func(s seenNode) has(node Position) bool {
	_, ok := s[node]
	return ok
}

func findAmountOfSides(garden []Position) int {
  //                      top     left     bottom right
  directions := [][2]int{{-1, 0}, {0, -1}, {1, 0}, {0, 1}}

  // for each row and each column, maintain a map of slices with nodes that are at the edge of the garden
  // remember which side they are on
  horizontalSides := map[int]map[int][]Position{}
  verticalSides := map[int]map[int][]Position{}

  for _, position := range garden {
    for i, direction := range directions {
      neighborPos := Position{position.x + direction[0], position.y + direction[1]}

      // node is on the edge, add to map for which side the edge is on
      if !slices.Contains(garden, neighborPos) {

        // if its a horizontal edge, add to horizontal
        if i % 2 == 0 {
          if horizontalSides[position.x] == nil {
            horizontalSides[position.x] = make(map[int][]Position)
          }
          horizontalSides[position.x][i] = append(horizontalSides[position.x][i], position)
          } else {
          if verticalSides[position.y] == nil {
            verticalSides[position.y] = make(map[int][]Position)
          }
          verticalSides[position.y][i] = append(verticalSides[position.y][i], position)
        }
      }
    }
  }

  totalSides := 0

  /*
    for both horizontal and vertical sides, i.e. every column and every row
    find the amount of continuos segments for both sides that edges can be on

    this can be done by getting all edges for both sides of each row or column
    sorting them ascending and then seeing how many segments there are
  */

  for _, row := range horizontalSides {
    for _, sideDirection := range row {
      slices.SortFunc(sideDirection, func(a Position, b Position) int {
        if a.y > b.y {
          return 1
        } else if a.y < b.y {
          return -1
        }
        return 0
      })

      // count the number of continous segments
      sides := 1
      for i := 1; i < len(sideDirection); i++ {
        if sideDirection[i].y > sideDirection[i-1].y + 1 {
          sides++
        }
      }
      totalSides += sides
    }
  }

  for _, row := range verticalSides {
    for _, sideDirection := range row {
      slices.SortFunc(sideDirection, func(a Position, b Position) int {
        if a.x > b.x {
          return 1
        } else if a.x < b.x {
          return -1
        }
        return 0
      })

      // count the number of continous segments
      sides := 1
      for i := 1; i < len(sideDirection); i++ {
        if sideDirection[i].x > sideDirection[i-1].x + 1 {
          sides++
        }
      }
      totalSides += sides
    }
  }

  return totalSides
}

func findAmountOfEdges(garden []Position) int {

	directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	edges := 0

  for _, position := range garden {
    for _, direction := range directions {
      neighborPos := Position{position.x + direction[0], position.y + direction[1]}

      if !slices.Contains(garden, neighborPos) {
        edges++
      }
    }
  }
	return edges
}


func main() {
	part2 := flag.Bool("part2", false, "Part 1 or 2")
	flag.Parse()

	if len(flag.Args()) < 1 {
		log.Fatal("Please provide a file path")
	}

	fileName := flag.Arg(0)
	gridSize := 140
	isTest := fileName == "test.txt"
	if isTest {
		gridSize = 10
	}

  file, err := os.Open(fileName)
  if err != nil {
    log.Fatal("Error reading file")
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	grid := make([][]string, gridSize)
	for i := range gridSize {
		grid[i] = make([]string, gridSize)
	}

	// first naive parse into grid
	rowCount := 0
	for scanner.Scan() {
		lineStrings := strings.Split(scanner.Text(), "")
		copy(grid[rowCount], lineStrings)

		rowCount++
	}

	// walk the grid and keep track of seen positions
	// when hitting a new position with the value that is not the previous's positions value,
	// start searching for the area. Keep track of these areas in some kind of map
	// always check each posiiton around me (recursion) -> if this the same string value, add to garden
	// when area is check, continue walking the grid

	seenPositions := seenNode{}
	currentGardenPositions := []Position{}
	allGardens := [][]Position{}
	directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	// heavy closure abuse
	var getGarden func(Position, Position)
	getGarden = func(position Position, previousPosition Position) {

		doesNotBelongToGardenAnymore := grid[position.x][position.y] != grid[previousPosition.x][previousPosition.y]
		// if node not part of garden or has been seen already, return
		if doesNotBelongToGardenAnymore || seenPositions.has(position) {
			return
		}

		// add this position to the garden
		seenPositions.add(position) // TODO: Fix proper tracking of seen.
		currentGardenPositions = append(currentGardenPositions, position)

		// for each direction, go to next node
		for _, direction := range directions {
			nextPos := Position{position.x + direction[0], position.y + direction[1]}

			// only if move is valid
			if (nextPos.x >= 0 && nextPos.x < gridSize && nextPos.y >= 0 && nextPos.y < gridSize) {
				getGarden(nextPos, position)
			}

		}
	}

	for row := 0; row < gridSize; row++ {
		for col := 0; col < gridSize; col++ {
			gridPos := Position{row, col}

			// if position has been consumed, skip
			if seenPositions.has(gridPos) {
				continue
			}

			// if new position, walk in all directions until garden boundary hit
			getGarden(gridPos, gridPos)

			// clear garden and mark position as seen
			allGardens = append(allGardens, currentGardenPositions)
			currentGardenPositions = []Position{}
		}
	}

	result := 0
  for _, garden := range allGardens {
    if *part2 {
      result += findAmountOfSides(garden) * len(garden)
    } else {
      result += findAmountOfEdges(garden) * len(garden)
    }
  }

	fmt.Println(result)
}
