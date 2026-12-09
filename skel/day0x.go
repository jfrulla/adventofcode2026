package main

import (
	"fmt"
	"os"
	"strings"
)

// ================= GLOBALS =================

// ================= STRUCTS & METHODS =================

// ================= MAIN =================
// main reads the test and real inputs, then prints the answers for both parts.
func main() {
	// Slurp up the test input
	testInputFileContents, err := os.ReadFile("testinput")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
	// Slurp up the input file
	inputFileContents, err := os.ReadFile("input")
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// process & parse the test input
	testInput, err := processInput(testInputFileContents)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	// process & parse the input file
	input, err := processInput(inputFileContents)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// get the answer for part 1 test input
	part1TestAnswer, err := part1(testInput)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Part 1 test answer: %d\n", part1TestAnswer)

	// get the answer for part 1
	part1Answer, err := part1(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Part 1 answer: %d\n", part1Answer)

	// get the answer for part 2 test input
	part2TestAnswer, err := part2(testInput)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Part 2 test answer: %d\n", part2TestAnswer)

	// get the answer for part 2
	part2Answer, err := part2(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Part 2 answer: %d\n", part2Answer)
}

// ================= HELPER FUNCTIONS =================

// processInput parses each line
func processInput(fileInput []byte) ([]string, error) {
	var input = []string{}

	// For each line in the input file
	lines := strings.Split(string(fileInput), "\n")
	for _, line := range lines {

		// skip empty lines
		if line == "" {
			continue
		}
		input = append(input, line)

	}
	return input, nil
}

// ================= PART 1 =================

// part1 takes the input and uses it to return the part1 answer.
func part1(input []string) (int, error) {

	return 0, nil
}

// ================= PART 2 =================

// part2 takes the input and uses it to return the part2 answer.
func part2(input []string) (int, error) {

	return 0, nil
}
