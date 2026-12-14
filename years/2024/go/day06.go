//go:build ignore

package main

import (
	"aoc/runners/go/aoc"
	"bufio"
	"io"
	"log"
	"strings"
)

func main() { aoc.Run(solve) }

type position struct{ row, col int }

func solve(file io.Reader, part2 bool) int {
	var grid []string
	var start position
	startDir := -1
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if col := strings.IndexAny(line, "^>v<"); col >= 0 {
			start = position{len(grid), col}
			startDir = strings.IndexByte("^>v<", line[col])
		}
		grid = append(grid, line)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	if startDir < 0 {
		log.Fatal("missing guard")
	}

	steps := [...]position{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}
	// Tag states by run so each obstacle trial can reuse the same storage.
	seen := make([][][4]int, len(grid))
	for row, line := range grid {
		seen[row] = make([][4]int, len(line))
	}
	var route []position
	walk := func(obstacle position, run int) bool {
		pos, dir := start, startDir
		for {
			state := &seen[pos.row][pos.col]
			if state[dir] == run {
				return true
			}
			if run == 1 && *state == [4]int{} {
				route = append(route, pos)
			}
			state[dir] = run

			step := steps[dir]
			next := position{pos.row + step.row, pos.col + step.col}
			if next.row < 0 || next.row >= len(grid) || next.col < 0 || next.col >= len(grid[next.row]) {
				return false
			}
			if next == obstacle || grid[next.row][next.col] == '#' {
				dir = (dir + 1) % len(steps)
			} else {
				pos = next
			}
		}
	}

	walk(position{-1, -1}, 1)
	if !part2 {
		return len(route)
	}

	// Only obstacles on the original route can alter it. Skip the start.
	loops := 0
	for i, obstacle := range route[1:] {
		if walk(obstacle, i+2) {
			loops++
		}
	}
	return loops
}
