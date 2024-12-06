package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

func validDirection(i int, j int, nRows int, nCols int) bool {
	if i >= 0 && i < nRows && j >= 0 && j < nCols {
		return true
	}
	return false
}

func main() {

	part2 := flag.Bool("part2", false, "Part 1 or 2")
	flag.Parse()

	if len(flag.Args()) < 1 {
		log.Fatal("Please provide a file path")
		os.Exit(1)
	}

	file, err := os.Open(flag.Arg(0))
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	grid := make([][]string, 0)
	for scanner.Scan() {
		row := scanner.Text()
		grid = append(grid, strings.Split(row, ""))
	}
	nRows, nCols := len(grid), len(grid[0])

	directions := [8][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

	collectWord := func(i int, j int, dirMoveX int, dirMoveY int) string {
		word := ""
		for k := 0; k < 4; k++ {
			if !validDirection(i, j, nRows, nCols) {
				break
			}
			word += grid[i][j]
			i += dirMoveX
			j += dirMoveY
		}
		return word
	}

	findX := func(i int, j int) bool {
		toCheckPrimary := [3][2]int{{-1, -1}, {0,0}, {1, 1}}
		toCheckSecondary := [3][2]int{{-1, 1}, {0,0}, {1, -1}}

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
	for i := 0; i < nRows; i++ {
		for j := 0; j < nCols; j++ {
			if (*part2 && grid[i][j] == "A") {
				if findX(i, j) {
					count++
				}
			}
			if (!*part2) {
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
