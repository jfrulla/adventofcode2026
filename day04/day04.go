package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

// ================= GLOBALS =================
var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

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

// procesInput takes the entire bytestring from the file
// and transforms it into a datastructure suitable for processing
func processInput(fileInput []byte) ([][]rune, error) {
	var input = [][]rune{}

	// For each line in the input file
	lines := strings.Split(string(fileInput), "\n")
	for _, line := range lines {

		// skip empty lines
		if line == "" {
			continue
		}

		// convert each line to a slice of runes then
		// append that slice of runes as a row in the forest grid
		input = append(input, []rune(line))

	}
	return input, nil
}

// ================= PART 1 =================
func part1(input [][]rune) int {
	totalInstructions := 0

	for _, row := range input {
		for cellIdx, _ := range row {
			instructions := slices.Clone(row[:cellIdx+1])
			check := checkValidInstructions(instructions, row)
			if len(check) > 0 {
				totalInstructions += len(check)
				break
			}
		}
	}

	return totalInstructions
}

func checkValidInstructions(instructions []rune, barcode []rune) []rune {
	if len(instructions) < 1 {
		return []rune{}
	}
	j := 0
	for _, cell := range barcode {
		if cell != '?' {
			if instructions[j] == '?' {
				for _, color := range colors {
					candidateInstructions := slices.Clone(instructions)
					candidateInstructions[j] = color
					check := checkValidInstructions(candidateInstructions, barcode)
					if len(check) > 0 {
						return check
					}
				}
				return []rune{}
			} else if instructions[j] != cell {
				return []rune{}
			}
		}
		j++
		if j == len(instructions) {
			j = 0
		}
	}
	return instructions
}

// ================= PART 2 =================
func part2(input [][]rune) int {
	totalInstructions := 0
	totalCode := []rune{}

	for _, row := range input {
		for _, cell := range row {
			totalCode = append(totalCode, cell)
		}
	}

	for idx, _ := range totalCode {
		instructions := slices.Clone(totalCode[:idx+1])
		check := checkValidInstructions(instructions, totalCode)
		if len(check) > 0 {
			totalInstructions += len(check)
			break
		}
	}

	return totalInstructions
}
