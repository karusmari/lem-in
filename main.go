package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	// Check command line arguments
	if len(os.Args) != 2 {
		fmt.Println("USAGE: go run . <input_file>")
		os.Exit(1)
	}

	// Parse input file
	colony, err := parseInput(os.Args[1])
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	// Find paths
	paths := findPaths(colony)
	if len(paths) == 0 {
		fmt.Println("ERROR: no valid path found")
		os.Exit(1)
	}

	// Simulate ant movement
	turns := simulateMovement(colony, paths)
	if len(turns) == 0 {
		fmt.Println("ERROR: simulation failed")
		os.Exit(1)
	}

	fmt.Printf("Simulation completed in %d turns:\n", len(turns))
	// this prints out the moves made by each ant in each turn
	for i, turn := range turns {
		moves := make([]string, len(turn.Moves))
		for j, move := range turn.Moves {
			moves[j] = fmt.Sprintf("L%d-%s", move.AntID, move.RoomName)
		}
		fmt.Printf("Turn %d: %s\n", i+1, strings.Join(moves, " "))
	}
}
