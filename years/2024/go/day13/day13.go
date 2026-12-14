package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

type StepInfo struct {
	A, B, Prize [2]int
}

func canBeCastToIntWithoutDecimals(f float64) bool {
	return f == float64(math.Floor(float64(f)))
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
	rowCount := 1
	parsedBlocks := 0
	currentSteps := [2][2]int{}

	stepInfo := map[int]StepInfo{}

	// worst parsing ever.
	for scanner.Scan() {
		lineNum := rowCount % 3
		lineStrings := strings.Split(scanner.Text(), ":")

		// this is ugly  as hell
		if len(lineStrings) <= 1 {
			rowCount++
			continue
		}

		steps := [2]int{}
		if lineNum == 1 || lineNum == 2 {
			for i, buttonInfo := range strings.Split(lineStrings[1], ",") {
				stepStrings := strings.Split(buttonInfo, "+")
				stepSize, _ := strconv.Atoi(stepStrings[1])
				steps[i] = stepSize
			}
			if lineNum == 1 {
				currentSteps[0] = steps
			} else if lineNum == 2 {
				currentSteps[1] = steps
			}

		} else if lineNum == 0 {
			prizePos := [2]int{}
			for i, buttonInfo := range strings.Split(lineStrings[1], ",") {
				stepStrings := strings.Split(buttonInfo, "=")
				prizePosPart, _ := strconv.Atoi(stepStrings[1])
				prizePos[i] = prizePosPart
			}

			stepInfo[parsedBlocks] = StepInfo{currentSteps[0], currentSteps[1], prizePos}
			currentSteps = [2][2]int{}
			rowCount = 0
			parsedBlocks++
			continue
		}

		rowCount++
	}

	result := int64(0)
	for _, prizeInfo := range stepInfo {

		aX, aY := prizeInfo.A[0], prizeInfo.A[1]
		bX, bY := prizeInfo.B[0], prizeInfo.B[1]
		prizeX, prizeY := prizeInfo.Prize[0], prizeInfo.Prize[1]
		if *part2 {
			prizeX, prizeY = prizeInfo.Prize[0] + 10000000000000, prizeInfo.Prize[1] + 10000000000000
		}

		// funny "simplyfying" - why did i never pay attention in math class?
		nPressesB := float64(prizeY * aX - prizeX * aY) / float64(bY * aX - bX * aY)
		nPressesA := float64(float64(prizeX) - float64(bX) * nPressesB) / float64(aX)

		if !*part2 {
			if nPressesA >= 100 || nPressesB >= 100 {
				continue
			}
		}

		if nPressesA >= 0 && nPressesB >= 0 && canBeCastToIntWithoutDecimals(nPressesA) && canBeCastToIntWithoutDecimals(nPressesB) {
			result += int64(nPressesA) * 3 + int64(nPressesB)
		}
	}

	fmt.Println(result)
}
