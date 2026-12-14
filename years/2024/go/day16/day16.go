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
	heap.Push(queue, &State{cost: 0, x: startX, y: startY, direction: 1})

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
			if grid[newX][newY] != "#" {
				moveCost := 1
				turnCost := (( newDirection - current.direction + 4) % 4) * 1000
				// too lazy to fix this
				if turnCost == 3000 {
					turnCost = 1000
				}
				totalCost := current.cost + moveCost + turnCost

				heap.Push(queue, &State{cost: totalCost, x: newX, y: newY, direction: newDirection})
			}
		}
		// mark position as seen
		visited[pos] = true
	}

	// if there is no path, result is 0
	return 0
}

func part2dickstra(grid [][]string, start [2]int, target [2]int) (int, map[[3]int]int, [3]int) {
	startX, startY, targetX, targetY := start[0], start[1], target[0], target[1]

	// min-heap for positions
	queue := &PriorityQueue{}
	heap.Init(queue)
	heap.Push(queue, &State{cost: 0, x: startX, y: startY, direction: 1})

	// keep track of visited with its cost
	visited := make(map[[3]int]int)

	for queue.Len() > 0 {
		current := heap.Pop(queue).(*State)

		// stop if path is found
		if current.x == targetX && current.y == targetY {
			// add target as well with its direction
			pos := [3]int{current.x, current.y, current.direction}
			visited[pos] = current.cost // FIXME: This needed?
			return current.cost, visited, pos
		}

		// if already visited with lower cost, continue
		pos := [3]int{current.x, current.y, current.direction}
		if cost, ok := visited[pos]; ok {
			if cost <= current.cost {
				continue
			}
		}

		for newDirection, move := range directions {

			newX, newY := current.x + move[0], current.y + move[1]

			// if new position is not wall, get the cost of moving there, then add the position to queue
			if grid[newX][newY] != "#" {
				moveCost := 1
				turnCost := (( newDirection - current.direction + 4) % 4) * 1000
				// too lazy to fix this
				if turnCost == 3000 {
					turnCost = 1000
				}
				totalCost := current.cost + moveCost + turnCost

				heap.Push(queue, &State{cost: totalCost, x: newX, y: newY, direction: newDirection})
			}
		}
		// mark position as seen with current cost
		visited[pos] = current.cost
	}

	// if there is no path, result is 0
	return 0, visited, [3]int{}
}

// Then count all uniques and done (slow as fuck)
func findBestPositions(lowestCost int, target [2]int, visited map[[3]int]int, targetWithDirection [3]int) int {
	targetX, targetY := target[0], target[1]

 	bestPositions := make(map[[2]int]bool)

	queue := []State{{cost: lowestCost, x: targetX, y: targetY, direction: targetWithDirection[2]}}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		// current position is part of best path(s)
		bestPositions[[2]int{current.x, current.y}] = true

		// check neighbors going backwards
		for newDirection, move := range directions {
			newX, newY := current.x - move[0], current.y - move[1] // g

			key := [3]int{newX, newY, newDirection}
			cost, ok := visited[key]
			if !ok {
				continue
			}

			moveCost := 1
			turnCost := ((newDirection - current.direction + 4) % 4) * 1000
			if turnCost == 3000 {
				turnCost = 1000
			}

			totalCost := current.cost + moveCost + turnCost

			// Only add to the queue if the total cost matches the current cost
			if totalCost <= current.cost {
				queue = append(queue, State{cost: cost, x: newX, y: newY, direction: newDirection})
			}
		}
	}

	// Count the number of best path tiles
	return len(bestPositions)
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

	scanner := bufio.NewScanner(file)

	grid := [][]string{}
	pos := [2]int{}
	target := [2]int{}

	rowCount := 0
	for scanner.Scan() {

		row := []string{}
		line := strings.Split(scanner.Text(), "")
		for i, str := range line {
			if str == "S" {
				pos = [2]int{rowCount, i}
			}
			if str == "E" {
				target = [2]int{rowCount, i}
			}
			row = append(row, str)
		}
		grid = append(grid, row)

		rowCount++
	}

	result := 0
	if *part2 {
		lowestCost, visited, finalTarget := part2dickstra(grid, pos, target)
		fmt.Println(lowestCost)
		fmt.Println(visited)
		fmt.Println(finalTarget)
		result = findBestPositions(lowestCost, target, visited, finalTarget)
	} else {
		result = dijkstraSchmijkstra(grid, pos, target)
	}
	fmt.Println(result)
}

// TODO: Implement Part2 here!
