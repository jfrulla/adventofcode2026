package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// ================= GLOBALS =================
type OpType int

const (
	OpSimple OpType = iota
	OpMultiply
	OpDivide
	OpReplace
	OpOctal
	OpBksp
)

// ================= STRUCTS & METHODS =================

type op struct {
	opType   OpType
	firstOp  int
	secondOp int
}

func (o op) Operate(display int) (int, error) {
	switch o.opType {
	case OpSimple:
		if display == 0 {
			return o.firstOp, nil
		} else {
			catVal := strconv.Itoa(display) + strconv.Itoa(o.firstOp)
			retVal, err := strconv.Atoi(catVal)
			if err != nil {
				return 0, fmt.Errorf("error parsing %q: %v", catVal, err)
			}
			return retVal, nil
		}
	case OpMultiply:
		return display * o.firstOp, nil
	case OpDivide:
		return display / o.firstOp, nil
	case OpReplace:
		strDisplay := []rune(strconv.Itoa(display))
		strFirstOp := strconv.Itoa(o.firstOp)
		strSecOp := strconv.Itoa(o.secondOp)
		for idx, char := range strDisplay {
			if strFirstOp == string(char) {
				strDisplay[idx] = []rune(strSecOp)[0]
			}
		}
		retVal, err := strconv.Atoi(string(strDisplay))
		if err != nil {
			return 0, fmt.Errorf("error parsing %q: %v", strDisplay, err)
		}
		return retVal, nil
	case OpOctal:
		octal := strconv.FormatInt(int64(display), 8)
		retVal, err := strconv.Atoi(octal)
		if err != nil {
			return 0, fmt.Errorf("error parsing %q: %v", octal, err)
		}
		return retVal, nil
	case OpBksp:
		strDisplay := []rune(strconv.Itoa(display))
		newDisplay := strDisplay[:len(strDisplay)-1]
		if len(newDisplay) < 1 {
			newDisplay = []rune{'0'}
		}
		retVal, err := strconv.Atoi(string(newDisplay))
		if err != nil {
			return 0, fmt.Errorf("error parsing %q: %v", newDisplay, err)
		}
		return retVal, nil
	}
	return 0, fmt.Errorf("no valid operation detected")
}

// ================= MAIN =================
func main() {
	// Slurp up the input file
	inputFileContents, err := os.ReadFile("input")
	if err != nil {
		log.Fatal(err)
	}

	// process & parse the input file
	input, err := processInput(inputFileContents)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// get the answer for part 1
	part1Answer := part1(input)
	fmt.Printf("Part 1 answer: %d\n", part1Answer)

	// get the answer for part 2
	part2Answer := part2(input)
	fmt.Printf("Part 2 answer: %d\n", part2Answer)
}

// ================= HELPER FUNCTIONS =================

func processInput(fileInput []byte) ([]op, error) {
	var input = []op{}
	var err error
	//operations := []string{}

	// For each line in the input file
	lines := strings.Split(string(fileInput), "\n")
	for _, line := range lines {

		// skip empty lines
		if line == "" {
			continue
		}
		operations := strings.Fields(line)

		for _, operation := range operations {
			var newOp = op{}
			if operation == "[bksp]" {
				newOp.opType = OpBksp
			} else if operation == "[oct]" {
				newOp.opType = OpOctal
			}

			strippedOp := operation[1 : len(operation)-1]

			if strippedOp[0] == '*' {
				newOp.opType = OpMultiply
				newOp.firstOp, err = strconv.Atoi(string(strippedOp[1]))
				if err != nil {
					return nil, fmt.Errorf("error parsing operation %q: %v", operation, err)
				}
			} else if strippedOp[0] == '/' {
				newOp.opType = OpDivide
				newOp.firstOp, err = strconv.Atoi(string(strippedOp[1]))
				if err != nil {
					return nil, fmt.Errorf("error parsing operation %q: %v", operation, err)
				}
			} else if len(strippedOp) == 4 {
				newOp.opType = OpReplace
				newOp.firstOp, err = strconv.Atoi(string(strippedOp[0]))
				if err != nil {
					return nil, fmt.Errorf("error parsing operation %q: %v", operation, err)
				}
				newOp.secondOp, err = strconv.Atoi(string(strippedOp[3]))
				if err != nil {
					return nil, fmt.Errorf("error parsing operation %q: %v", operation, err)
				}
			} else {
				newOp.opType = OpSimple
				newOp.firstOp, err = strconv.Atoi(string(strippedOp[0]))
				if err != nil {
					return nil, fmt.Errorf("error parsing operation %q: %v", operation, err)
				}
			}

			input = append(input, newOp)
		}

	}
	return input, nil
}

// ================= PART 1 =================

func part1(input []op) int {
	return 0
}

// ================= PART 2 =================

func part2(input []op) int {
	return 0
}
