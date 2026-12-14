//go:build ignore

package main

import (
	"aoc2024/internal/aoc"
	"bufio"
	"fmt"
	"io"
	"strings"
)

func validDirection(i, j, nRows, nCols int) bool {
	if i >= 0 && i < nRows && j >= 0 && j < nCols {
		return true
	}
	return false
}

func main() { aoc.Run(solve) }

func solve(file io.Reader, part2 bool) {
	scanner := bufio.NewScanner(file)
	grid := make([][]string, 0)
	for scanner.Scan() {
		row := scanner.Text()
		grid = append(grid, strings.Split(row, ""))
	}
	nRows, nCols := len(grid), len(grid[0])

	directions := [8][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

	collectWord := func(i, j, dirMoveX, dirMoveY int) string {
		word := ""
		for range 4 {
			if !validDirection(i, j, nRows, nCols) {
				break
			}
			word += grid[i][j]
			i += dirMoveX
			j += dirMoveY
		}
		return word
	}

	findX := func(i, j int) bool {
		toCheckPrimary := [3][2]int{{-1, -1}, {0, 0}, {1, 1}}
		toCheckSecondary := [3][2]int{{-1, 1}, {0, 0}, {1, -1}}

		word := ""
		for _, direction := range toCheckPrimary {
			if !validDirection(i+direction[0], j+direction[1], nRows, nCols) {
				word = ""
				break
			}
			word += grid[i+direction[0]][j+direction[1]]
		}

		if word != "MAS" && word != "SAM" {
			return false
		}

		word = ""
		for _, direction := range toCheckSecondary {
			if !validDirection(i+direction[0], j+direction[1], nRows, nCols) {
				word = ""
				break
			}
			word += grid[i+direction[0]][j+direction[1]]
		}

		return word == "MAS" || word == "SAM"
	}

	count := 0
	for i := range nRows {
		for j := range nCols {
			if part2 && grid[i][j] == "A" {
				if findX(i, j) {
					count++
				}
			}
			if !part2 {
				for _, direction := range directions {
					word := collectWord(i, j, direction[0], direction[1])
					if word == "XMAS" {
						count++
					}
				}
			}
		}
	}
	fmt.Println(count)
}
