package main

import (
	"bufio"
	"container/heap"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

type State struct {
	cost, x, y, direction int
	history [][2]int
}

type PriorityQueue []*State

func (pq PriorityQueue) Len() int { return len(pq)}

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].cost < pq[j].cost
}

func (pq *PriorityQueue) Swap(i, j int) {
	(*pq)[i], (*pq)[j] = (*pq)[j], (*pq)[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, x.(*State))
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	*pq = old[0 : n-1]
	return item
}

var directions = [][2]int{
	{-1, 0}, // north
	{0, 1},  // east
	{1, 0},  // south
	{0, -1}, // west
}


func dijkstraSchmijkstra(grid [][]string, start [2]int, target [2]int) (int, [][2]int) {

	startX, startY, targetX, targetY := start[0], start[1], target[0], target[1]

	// min-heap for positions
	queue := &PriorityQueue{}
	heap.Init(queue)
	heap.Push(queue, &State{cost: 0, x: startX, y: startY, direction: 0, history: [][2]int{} })

	visited := make(map[[3]int]bool)

	for queue.Len() > 0 {

		current := heap.Pop(queue).(*State)

		// stop if path is found
		if current.x == targetX && current.y == targetY {
			return current.cost, append(current.history, [2]int{current.x, current.y})
		}

		// if already visited, don't treat again
		pos := [3]int{current.x, current.y, current.direction}
		if visited[pos] {
			continue
		}

		for newDirection, move := range directions {
			newX, newY := current.x+move[0], current.y+move[1]

			// if new position is not wall, get the cost of moving there, then add the position to queue
			if grid[newX][newY] != "#"  {
				totalCost := current.cost + 1

				newHistory := append([][2]int(nil), current.history...)
				newHistory = append(newHistory, [2]int{current.x, current.y})

				heap.Push(queue, &State{cost: totalCost, x: newX, y: newY, direction: newDirection, history: newHistory})
			}
		}
		// mark position as seen
		visited[pos] = true
	}

	// if there is no path, result is 0
	return 0, [][2]int{}
}

func doubleWalls(grid [][]string) [][2][2]int {
	var adjacentWalls [][2][2]int
	seen := make(map[string]bool) // map to track unique combinations

	for i := 1; i < len(grid)-1; i++ {
		for j := 1; j < len(grid[i])-1; j++ {
			if grid[i][j] == "#" {

				if grid[i-1][j] != "." || grid[i+1][j] != "." || grid[i][j-1] != "." || grid[i][j+1] != "." {
					continue
				}

				for _, move := range directions {
					newX, newY := i+move[0], j+move[1]
					if newX >= 1 && newX < len(grid)-1 && newY >= 1 && newY < len(grid[0])-1 && grid[newX][newY] == "#" {

						if grid[newX-1][newY] != "." || grid[newX+1][newY] != "." || grid[newX][newY-1] != "." || grid[newX][newY+1] != "." {
							continue
						}

						// Sort the coordinates so (x, y) and (x+1, y+1) are treated as the same pair
						coords := [][2]int{{i, j}, {newX, newY}}

						// Sort the two points lexicographically by (x, y) to avoid order-dependent duplicates
						if coords[0][0] > coords[1][0] || (coords[0][0] == coords[1][0] && coords[0][1] > coords[1][1]) {
							coords[0], coords[1] = coords[1], coords[0]
						}

						// Create a unique string key from the sorted coordinates
						key := fmt.Sprintf("%d,%d-%d,%d", coords[0][0], coords[0][1], coords[1][0], coords[1][1])

						if !seen[key] {
							seen[key] = true
							adjacentWalls = append(adjacentWalls, [2][2]int{{i, j}, {newX, newY}})
						}
					}
				}
			}
		}
	}
	return adjacentWalls
}

func allSingularWalls(grid [][]string) [][2]int {
	var walls [][2]int
	for i := 1; i < len(grid) - 1; i++ {
		for j := 1; j < len(grid[i]) - 1; j++ {
			if grid[i][j] == "#" {
				walls = append(walls, [2]int{i, j})
			}
		}
	}
	return walls
}

func main() {
	part2 := flag.Bool("part2", false, "Part 1 or 2")
	flag.Parse()

	if len(flag.Args()) < 1 {
		log.Fatal("Please provide a file path")
	}

  file, err := os.Open(flag.Arg(0))
  if err != nil {
    log.Fatal("Error reading file")
	}
	defer file.Close()

	gridSize := 141
	if flag.Arg(0) == "test.txt" {
		gridSize = 15
	}

	grid := make([][]string, gridSize)
	for i := range grid {
		grid[i] = make([]string, gridSize)
	}

	start := [2]int{}
	target := [2]int{}

	scanner := bufio.NewScanner(file)
	rowCount := 0
	for scanner.Scan() {
		rowStr := strings.Split(scanner.Text(), "")
		grid[rowCount] = rowStr

		for col, cand := range rowStr {
			if cand == "S" {
				start = [2]int{rowCount, col}
				grid[rowCount][col] = "."
				break
			} else if cand == "E" {
				target = [2]int{rowCount, col}
				grid[rowCount][col] = "."
				break
			}
		}
		rowCount++
	}

	if !*part2 {
		gridCopy := make([][]string, gridSize)
    for i := range grid {
			gridCopy[i] = append([]string(nil), grid[i]...)
    }

		result := 0
		original, _ := dijkstraSchmijkstra(grid, start, target)
		singleWalls, doubleWalls := allSingularWalls(grid), doubleWalls(grid)

		for _, single := range singleWalls {
			grid[single[0]][single[1]] = "."
			newPathLength, _ := dijkstraSchmijkstra(grid, start, target)
			if newPathLength < original {
				result += 1
			}

			for i := range gridCopy {
				grid[i] = append([]string(nil), gridCopy[i]...)
			}
		}

		for _, double := range doubleWalls {
			grid[double[0][0]][double[0][1]] = "."
			grid[double[1][0]][double[1][1]] = "."

			for row := range grid {
				fmt.Println(grid[row])
			}

			newPathLength, _ := dijkstraSchmijkstra(grid, start, target)
			if newPathLength < original {
				result += 1
			}

			for i := range gridCopy {
				grid[i] = append([]string(nil), gridCopy[i]...)
			}
		}


		fmt.Println(result, original)

	}
}

// can't b
func longestBalanced(s string) int {
    biggestPossible := len(s) - 1
    done := false

    for {
        if biggestPossible == 1 {
            break
        }

        // slide window, check if the condition is true for it
        for i:=0; i < (len(s) - biggestPossible); i++ {
            isBalanced := true
            window := s[i:i+biggestPossible]

            // populate balanced map
            charsCount := make(map[rune]int)
            for j:=0; j < len(window); j++ {
                char := window[j]
                existing, ok := charsCount[char]
                if ok {
                    charsCount[char] = existing + 1
                } else {
                    charsCount[char] = 1
                }
            }

            var values []int
            for key, value := range charsCounts {
                values = append(values, value)
            }

            for k := 1; k < len(values); k++ {
                if values[k] != values[0] {
                    isBalanced = false
                    break
                }
            }

            if isBalanced == true {
                done = true
                break
            }
        }

        // no balanced substrings for windows, decrease window size
        biggestPossible = biggestPossible - 1
    }

    return biggestPossible
}

func getConcatenation(nums []int) []int {
    solution := make([]int, 0, len(nums) *2)
    offset := len(nums) / 2
    if len(nums) % 2 != 0 {
        offset += 1
    }

    for i, num := range nums {
        println(i, num)
        solution[i] = num
        solution[i + offset] = num
    }

    return solution
}
