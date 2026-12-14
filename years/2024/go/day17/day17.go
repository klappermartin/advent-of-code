package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"reflect"
	"strconv"
	"strings"
)

func getComboOperand(operand int, registers map[string]int64) int64 {
	switch operand {
	case 4:
		return registers["A"]
	case 5:
		return registers["B"]
	case 6:
		return registers["C"]
	case 7:
		return -1
	default:
		return int64(operand)
	}
}

func runProgram(instructionPointer int, program []int, registers map[string]int64) []string {
	programOutput := []string{}
	for instructionPointer < len(program) {
		opCode, operandLiteral := program[instructionPointer], program[instructionPointer + 1]

		operandCombo := getComboOperand(operandLiteral, registers)

		// invalid code
		if operandCombo == -1 {
			break
		}

		if opCode == 0 { // adv
			registers["A"] = registers["A"] >> operandCombo
		} else if opCode == 1 { // bxl
			registers["B"] = registers["B"] ^ int64(operandLiteral)
		} else if opCode == 2 { // bst
			registers["B"] = operandCombo & 0b111
		} else if opCode == 3 { // jnz
			if !(registers["A"] == 0) {
				instructionPointer = operandLiteral
				continue
			}
		} else if opCode == 4 { // bxc
			registers["B"] = registers["B"] ^ registers["C"]
		} else if opCode == 5 { // out
			programOutput = append(programOutput, strconv.Itoa(int(int64(operandCombo) & 0b111)))
		} else if opCode == 6 { // bdv
			registers["B"] = registers["A"] / ( 1 << operandCombo)
		} else if opCode == 7 { // cdv
			registers["C"] = registers["A"] / ( 1 << operandCombo)
		}

		instructionPointer += 2
	}
	return programOutput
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
	registers := map[string]int64{}
	program := []int{}

	isProgram := false
	for scanner.Scan() {

		fullLine := scanner.Text()
		if fullLine == "" {
			isProgram = true
			continue
		}

		if !isProgram {
			split := strings.Split(fullLine, ":")
			register, initStr := strings.Fields(split[0])[1], strings.Trim(split[1], " ")
			initVal, _ := strconv.ParseInt(initStr, 0, 64)

			registers[register] = initVal

		} else {
			instructions := strings.Split(strings.Fields(fullLine)[1], ",")

			for i := 0; i < len(instructions) - 1; i += 2 {
				opcode, _ := strconv.Atoi(instructions[i])
				instr, _ := strconv.Atoi(instructions[i + 1])

				program = append(program, opcode)
				program = append(program, instr)
			}
		}
	}

	var result []string
	if !*part2 {
		result = runProgram(0, program, registers)
		fmt.Println(strings.Join(result, ","))
	} else {
		// register A is only ever re-assigned with a right-shift of 3
		// the program only exits on jnz instruction, only if A is 0
		// between the previous jnz instruction and the last one, A must have been < 0b111
		// this means there exists at least 1 value of A < 8 for which the last output happens
		// so find all those possible values by trial and error
		// then, the output starting at the previous position  must have been produces
		// by some A such that (possible << 0b111) + 0b000 <= A <= (possible << 0b111) + 0b111
		// so we can try those too and move backwards int the program output
		// for all possible values of A from the previous iteration that the next iteration works
		// only keep the smallest one and discard the rest
		fmt.Println(solvePart2(program))
	}

}

func solvePart2(program []int) int64 {
	programStr := make([]string, len(program))
	for i, out := range program {
		str := strconv.Itoa(out)
		programStr[i] = str
	}

	possibles := []int64{0}
	for i := 0; i < len(program); i++ {
		nextPossibles := []int64{}

		for _, possible := range possibles {
			for j := int64(0); j < 8; j++ {
				next := int64(possible * 8 + j)
				result := runProgram(0, program, map[string]int64{"A": next, "B": 0, "C": 0})

        // FIXME: Ass.
        lastN := len(programStr) - 2*i - 1
				fmt.Println(programStr, len(programStr), i, lastN, programStr[lastN:], result)
				if reflect.DeepEqual(result, programStr[lastN:]) {
					fmt.Println("reached with", i, next)
					nextPossibles = append(nextPossibles, next)

					if i == len(program) - 1 {
						return next
					}
				}
			}
		}
		possibles = nextPossibles
	}
	return int64(0)
}
