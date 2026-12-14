package main

import (
	"bufio"
	"container/heap"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

type State struct {
	cost, x, y, direction int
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


func dijkstraSchmijkstra(grid [][]string, start [2]int, target [2]int) int {

	startX, startY, targetX, targetY := start[0], start[1], target[0], target[1]

	// min-heap for positions
	queue := &PriorityQueue{}
	heap.Init(queue)
	heap.Push(queue, &State{cost: 0, x: startX, y: startY, direction: 0})

	visited := make(map[[3]int]bool)

	for queue.Len() > 0 {

		current := heap.Pop(queue).(*State)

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
			if newX >= 0 && newX <= target[0] && newY >= 0 && newY <= target[1] && grid[newX][newY] != "#"  {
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

	rowCountMax := 1024
	gridSize := 71
	if flag.Arg(0) == "test.txt" {
		gridSize = 7
		rowCountMax = 12
	}

	if *part2 {
		rowCountMax = 5000
	}

	// make grid
	grid := make([][]string, gridSize)
	for i := range grid {
		grid[i] = make([]string, gridSize)
	}

	// initialize grid
	for i := 0; i < gridSize; i++ {
		for j := 0; j < gridSize; j++ {
				grid[i][j] = "."
		}
	}

	// fill grid
	scanner := bufio.NewScanner(file)
	rowCount := 0
	for scanner.Scan() && rowCount < rowCountMax {
		coordStrings := strings.Split(scanner.Text(), ",")
		y, _ := strconv.Atoi(coordStrings[0])
		x, _ := strconv.Atoi(coordStrings[1])

		grid[x][y] = "#"

		if *part2 {
			// not too slow, just do it.
			result := dijkstraSchmijkstra(grid, [2]int{0, 0}, [2]int{gridSize - 1, gridSize - 1})
			fmt.Println("processed", rowCount)
			if result == 0 {
				fmt.Println("no path after this", y, x)
				return
			}
		}

		rowCount++
	}

	result := dijkstraSchmijkstra(grid, [2]int{0, 0}, [2]int{gridSize - 1, gridSize - 1})
	fmt.Println(result)
}
