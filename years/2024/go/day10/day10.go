package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"strings"
)

type Position struct {
	x, y int
}

func findReachableNines(start Position, grid [][]int) map[Position]bool {
	visited := make(map[Position]bool)
	queue := []Position{start}
	reachableNines := make(map[Position]bool)

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		if visited[current] {
			continue
		}

		visited[current] = true

		if grid[current.x][current.y] == 9 {
			reachableNines[current] = true
		}

		directions := []Position{
			{-1, 0},
			{1, 0},
			{0, -1},
			{0, 1},
		}

		for _, direction := range directions {
			x, y := current.x+direction.x, current.y+direction.y
			if x >= 0 && x < len(grid) && y >= 0 && y < len(grid[0]) {
				if !visited[Position{x: x, y: y}] && grid[x][y] == grid[current.x][current.y]+1 {
					queue = append(queue, Position{x: x, y: y})
				}
			}
		}
	}
	return reachableNines
}

func findReachableNinesWithPaths(start Position, grid [][]int) int {
	ways := make(map[Position]int)
	ways[start] = 1

	positions := []Position{}
	for x := 0; x < len(grid); x++ {
		for y := 0; y < len(grid[0]); y++ {
			positions = append(positions, Position{x: x, y: y})
		}
	}

	sort.Slice(positions, func(i, j int) bool {
		return grid[positions[i].x][positions[i].y] < grid[positions[j].x][positions[j].y]
	})

	directions := []Position{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

	for _, current := range positions {
		for _, direction := range directions {
			nextX, nextY := current.x+direction.x, current.y+direction.y
			if nextX >= 0 && nextX < len(grid) && nextY >= 0 && nextY < len(grid[0]) {
				nextPos := Position{x: nextX, y: nextY}
				if grid[nextX][nextY] == grid[current.x][current.y]+1 {
					ways[nextPos] += ways[current]
				}
			}
		}
	}

	// Sum all paths leading to height 9
	result := 0
	for pos, count := range ways {
		if grid[pos.x][pos.y] == 9 {
			result += count
		}
	}

	return result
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
	grid := [][]int{}
	zeros := [][]int{}

	i := 0
	for scanner.Scan() {
		lineStrings := strings.Split(scanner.Text(), "")
		numbers := []int{}
		for j := 0; j < len(lineStrings); j++ {
			num, _ := strconv.Atoi(lineStrings[j])

			if num == 0 {
				zeros = append(zeros, []int{i, j})
			}

			numbers = append(numbers, num)
		}

		grid = append(grid, numbers)
		i++
	}

	result := 0
		for _, zero := range zeros {
			if *part2 {
					result += findReachableNinesWithPaths(Position{x: zero[0], y: zero[1]}, grid)
			} else {
				reachableNines := findReachableNines(Position{x: zero[0], y: zero[1]}, grid)
				result += len(reachableNines)
		}
	}

	fmt.Println(result)
}
