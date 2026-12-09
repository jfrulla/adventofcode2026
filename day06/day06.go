package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

// ================= GLOBALS =================

// ================= STRUCTS & METHODS =================
type Vertex struct {
	Id          int
	Connections []int
}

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

	// get the answer for part 2
	part2Answer1, part2Answer2, err := part2(input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Part 2 answer: %d,%d\n", part2Answer1, part2Answer2)
}

// ================= HELPER FUNCTIONS =================

// processInput parses each line
func processInput(fileInput []byte) ([][]int, error) {
	input := map[int][]int{}

	// For each line in the input file
	lines := strings.Split(string(fileInput), "\n")
	for _, line := range lines {

		// skip empty lines
		if line == "" {
			continue
		}

		// split the vertex from its connections
		parts := strings.Split(line, "-")
		id, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("error parsing id of %q: %v", line, err)
		}

		// create the datastructure for this vertex
		if _, ok := input[id]; !ok {
			input[id] = []int{}
		}

		// add the connections to the vertex
		connections := strings.Split(parts[1], ",")
		for _, conn := range connections {
			connId, err := strconv.Atoi(conn)
			if err != nil {
				return nil, fmt.Errorf("error parsing connection id %q: %v", conn, err)
			}

			// if the connection is not already associated with the vertex
			// then associate it
			if !slices.Contains(input[id], connId) {
				input[id] = append(input[id], connId)
			}

			// if the connection does not have a vertex entry yet
			// then create it and add THIS vertex as one of its connections
			if _, ok := input[connId]; ok {
				input[connId] = append(input[connId], id)
			} else {
				input[connId] = []int{id}
			}
		}
	}
	return createGrid(input), nil
}

func createGrid(input map[int][]int) [][]int {
	var inputGrid = [][]int{}

	// lets start by finding any corner
	for k, v := range input {
		if len(v) == 2 {
			inputGrid = append(inputGrid, []int{k, v[0]})
			inputGrid = append(inputGrid, []int{v[1]})
			break
		}
	}

	// fill in our top row
	for i := 1; ; i++ {
		//connections of the current element
		conns := input[inputGrid[0][i]]

		// if we're at a corner, exit the loop
		if len(conns) < 3 {
			break
		}

		// for each connection in the current element
		for j := 0; j < len(conns); j++ {
			// if there are less than 4 connections and it's not
			// the value of the prior element in the loop
			if conns[j] != inputGrid[0][i-1] && len(input[conns[j]]) < 4 {
				//then append to inputGrid's row
				inputGrid[0] = append(inputGrid[0], conns[j])
			}
		}
	}

	// fill in our left column
	for i := 1; ; i++ {
		//connections of the current element
		conns := input[inputGrid[i][0]]

		// if we're at a corner, exit the loop
		if len(conns) < 3 {
			break
		}

		// for each connection in the current element
		for j := 0; j < len(conns); j++ {
			// if there are less than 4 connections and it's not
			// the value of the prior element in the loop
			if conns[j] != inputGrid[i-1][0] && len(input[conns[j]]) < 4 {
				//then append to inputGrid's column
				inputGrid = append(inputGrid, []int{conns[j]})
			}
		}
	}

	// now fill in the remainder of the grid
	for col := 1; col < len(inputGrid); col++ {
		for row := 1; row < len(inputGrid[0]); row++ {

			// for every element get all connections of the element
			// above and the element to the left of spot we're trying to fill
			topConns := input[inputGrid[col-1][row]]
			leftConns := input[inputGrid[col][row-1]]

			// find the intersection of those connections
			for _, i := range topConns {
				for _, j := range leftConns {

					// those connections share exactly 2 IDs:
					// the ID in THIS spot, and the ID of the element
					// to the topleft.
					if i == j && i != inputGrid[col-1][row-1] {
						inputGrid[col] = append(inputGrid[col], i)
					}
				}
			}
		}
	}
	return inputGrid
}

func flipGrid(inputGrid [][]int) [][]int {
	newGrid := [][]int{}
	for i, row := range inputGrid {
		for j, cell := range row {
			if i == 0 {
				newGrid = append(newGrid, []int{cell})
			} else {
				newGrid[j] = append(newGrid[j], cell)
			}
		}
	}
	return newGrid
}

func rotateGrid(inputGrid [][]int) [][]int {
	newGrid := [][]int{}
	for i, row := range slices.Backward(inputGrid) {
		for j, cell := range row {
			if i == (len(inputGrid) - 1) {
				newGrid = append(newGrid, []int{cell})
			} else {
				newGrid[j] = append(newGrid[j], cell)
			}
		}
	}
	return newGrid
}

// this stupid problem uses relative offsets
// for grid indicies
func checkCorrectGridPosition(grid [][]int) (bool, int, int) {
	for i, row := range grid {
		for j, _ := range row {
			if grid[i][j] == 1 {
				if (i+29-47) > 0 && (i+56-47) < len(grid) && (j+59-30) < len(row) {
					if grid[i+29-47][j+59-30] == 2 && grid[i+56-47][j+35-30] == 3 {
						return true, i, j
					}
				}
			}
		}
	}
	return false, 0, 0
}

// ================= PART 1 =================

// part1 takes the input and uses it to return the part1 answer.
func part1(input [][]int) (int, error) {
	lenCol := len(input)
	lenRow := len(input[0])
	midCol := lenCol / 2
	midRow := lenRow / 2
	return input[midCol][midRow], nil
}

// ================= PART 2 =================

// part2 takes the input and uses it to return the part2 answer.
func part2(input [][]int) (int, int, error) {
	grid := slices.Clone(input)
	found := false
	retCol := 0
	retRow := 0
	xOffset := 0
	yOffset := 0

	// rotate and check, rotate and check
	for x := 0; x < 4; x++ {
		// check if our indicies are correct
		found, xOffset, yOffset = checkCorrectGridPosition(grid)
		if found {
			break
		} else {
			grid = rotateGrid(grid)
		}
	}

	if !found {
		// flip it
		grid = flipGrid(grid)

		// rotate and check, rotate and check
		for x := 0; x < 4; x++ {
			found, xOffset, yOffset = checkCorrectGridPosition(grid)
			if found {
				break
			} else {
				grid = rotateGrid(grid)
			}
		}
	}

	if found {
		for i, row := range grid {
			for j, _ := range row {
				if grid[i][j] == 2026 {
					retCol = i + (47 - xOffset)
					retRow = j + (30 - yOffset)
				}
			}
		}
	}

	return retCol, retRow, nil
}
