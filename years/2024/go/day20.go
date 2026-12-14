//go:build ignore

package main

import (
	"aoc2024/internal/aoc"
	"bufio"
	"container/heap"
	"fmt"
	"io"
	"log"
	"strings"
)

type State struct {
	cost, x, y, direction int
}

type PriorityQueue []*State

func (pq *PriorityQueue) Len() int { return len(*pq) }

func (pq *PriorityQueue) Less(i, j int) bool {
	return (*pq)[i].cost < (*pq)[j].cost
}

func (pq *PriorityQueue) Swap(i, j int) {
	(*pq)[i], (*pq)[j] = (*pq)[j], (*pq)[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	*pq = append(*pq, mustState(x))
}

func mustState(x any) *State {
	state, ok := x.(*State)
	if !ok {
		panic("priority queue expects *State")
	}
	return state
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

func dijkstraSchmijkstra(grid [][]string, start, target [2]int) int {
	startX, startY, targetX, targetY := start[0], start[1], target[0], target[1]

	// min-heap for positions
	queue := &PriorityQueue{}
	heap.Init(queue)
	heap.Push(queue, &State{cost: 0, x: startX, y: startY, direction: 0})

	visited := make(map[[3]int]bool)

	for queue.Len() > 0 {

		current := mustState(heap.Pop(queue))

		// stop if path is found
		if current.x == targetX && current.y == targetY {
			return current.cost
		}

		// if already visited, don't treat again
		pos := [3]int{current.x, current.y, current.direction}
		if visited[pos] {
			continue
		}

		for newDirection, move := range directions {
			newX, newY := current.x+move[0], current.y+move[1]

			// if new position is not wall, get the cost of moving there, then add the position to queue
			if grid[newX][newY] != "#" {
				totalCost := current.cost + 1

				heap.Push(queue, &State{cost: totalCost, x: newX, y: newY, direction: newDirection})
			}
		}
		// mark position as seen
		visited[pos] = true
	}

	// if there is no path, result is 0
	return 0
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
	for i := 1; i < len(grid)-1; i++ {
		for j := 1; j < len(grid[i])-1; j++ {
			if grid[i][j] == "#" {
				walls = append(walls, [2]int{i, j})
			}
		}
	}
	return walls
}

func main() { aoc.Run(solve) }

func solve(file io.Reader, part2 bool) {
	if part2 {
		log.Fatal("part 2 is not implemented")
	}

	gridSize := 141
	if aoc.Sample() {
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

	if !part2 {
		gridCopy := make([][]string, gridSize)
		for i := range grid {
			gridCopy[i] = append([]string(nil), grid[i]...)
		}

		result := 0
		original := dijkstraSchmijkstra(grid, start, target)
		singleWalls, doubleWalls := allSingularWalls(grid), doubleWalls(grid)

		for _, single := range singleWalls {
			grid[single[0]][single[1]] = "."
			newPathLength := dijkstraSchmijkstra(grid, start, target)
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

			newPathLength := dijkstraSchmijkstra(grid, start, target)
			if newPathLength < original {
				result += 1
			}

			for i := range gridCopy {
				grid[i] = append([]string(nil), gridCopy[i]...)
			}
		}

		fmt.Println(result)

	}
}
