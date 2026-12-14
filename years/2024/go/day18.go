//go:build ignore

package main

import (
	"aoc/runners/go/aoc"
	"bufio"
	"container/heap"
	"fmt"
	"io"
	"strconv"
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
			if newX >= 0 && newX <= target[0] && newY >= 0 && newY <= target[1] && grid[newX][newY] != "#" {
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

func main() { aoc.Run(solve) }

func solve(file io.Reader, part2 bool) string {
	rowCountMax := 1024
	gridSize := 71
	if aoc.Sample() {
		gridSize = 7
		rowCountMax = 12
	}

	if part2 {
		rowCountMax = 5000
	}

	// make grid
	grid := make([][]string, gridSize)
	for i := range grid {
		grid[i] = make([]string, gridSize)
	}

	// initialize grid
	for i := range gridSize {
		for j := range gridSize {
			grid[i][j] = "."
		}
	}

	// fill grid
	scanner := bufio.NewScanner(file)
	rowCount := 0
	for scanner.Scan() && rowCount < rowCountMax {
		coordStrings := strings.Split(scanner.Text(), ",")
		y := aoc.Must(strconv.Atoi(coordStrings[0]))
		x := aoc.Must(strconv.Atoi(coordStrings[1]))

		grid[x][y] = "#"

		if part2 {
			// not too slow, just do it.
			result := dijkstraSchmijkstra(grid, [2]int{0, 0}, [2]int{gridSize - 1, gridSize - 1})

			if result == 0 {
				return fmt.Sprintf("%d,%d", y, x)
			}
		}

		rowCount++
	}

	result := dijkstraSchmijkstra(grid, [2]int{0, 0}, [2]int{gridSize - 1, gridSize - 1})
	return strconv.Itoa(result)
}
