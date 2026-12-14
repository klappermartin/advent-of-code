package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"strings"
)

type antinodeSet map[[2]int]struct{}

func(s antinodeSet) add(antinode [2]int) {
	s[antinode] = struct{}{}
}

func isInBounds(newPosX int, newPosY int, rowSize int, colSize int) bool{
	return newPosX >= 0 && newPosX < rowSize && newPosY >= 0 && newPosY < colSize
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

	locations := make(map[string][][2]int)

	// read file
	row := 0
	colSize := 0
	for scanner.Scan() {

		chars := strings.Split(scanner.Text(), "")
		colSize = len(chars)

		for col, char := range chars {
			if char != "." {

				existingForChart, ok := locations[char]
				if ok {
					locations[char] = append(existingForChart, [2]int{row, col})
				} else {
					newSlice := [2]int{row, col}
					locations[char] = [][2]int{newSlice}
				}
			}
		}
		row++
	}

	antinodes := antinodeSet{}

	// for each separate antenna-type, determine the antinodes
	for _, positions := range locations {
		for i, pos := range positions {
			x, y := pos[0], pos[1]
			restPositions := make([][2]int, 0, len(positions) -1)

			// fuck append
			restPositions = append(restPositions, positions[:i]...)
			restPositions = append(restPositions, positions[i+1:]...)

			// compare with each other position
			for _, otherPos := range restPositions {
				otherPosX, otherPosY := otherPos[0], otherPos[1]
				diffX, diffY := otherPosX - x, otherPosY - y
				newPosX, newPosY := otherPosX + diffX, otherPosY + diffY

				if *part2 {
					// add antinodes if matching is found
					antinodes.add([2]int{x, y})
					antinodes.add([2]int{otherPosX, otherPosY})

					// increase x and y until oob
					for isInBounds(newPosX, newPosY, row, colSize) {
						antinodes.add([2]int{newPosX, newPosY})

						otherPosX, otherPosY = newPosX, newPosY
						newPosX, newPosY = otherPosX + diffX, otherPosY + diffY
					}
				} else {
					if isInBounds(newPosX, newPosY, row, colSize) {
						antinodes.add([2]int{newPosX, newPosY})
					}
				}
			}
		}
	}
	fmt.Println(len(antinodes))
}
