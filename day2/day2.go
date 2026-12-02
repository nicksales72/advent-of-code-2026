package main

import (
	"fmt"
	"os"
)

func colourDistance(from, to int) int {
	d := (to - from + 6) % 6
	if d == 0 {
		return 6
	}
	return d
}

func part1(robotProgram []byte, colourOrder map[byte]int) int {
	distance := 0
	currentColour := byte('r')

	for _, colour := range robotProgram {
		distance += colourDistance(colourOrder[currentColour], colourOrder[colour])
		currentColour = colour
	}

	return distance
}

func part2(robotProgram []byte, colourOrder map[byte]int) int {
	colourCount := make(map[byte]int)

	for _, colour := range robotProgram {
		colourCount[colour]++
	}

	distance := 0
	currentColour := byte('r')

	// optimal order: r -> v -> b -> g -> y -> o
	for _, colour := range []byte("rvbgyo") {
		count := colourCount[colour]

		if count == 0 {
			continue
		}

		distance += colourDistance(colourOrder[currentColour], colourOrder[colour]) + 6*(count-1)

		currentColour = colour
	}

	return distance
}

func main() {
	robotProgram, _ := os.ReadFile("input.txt")
	colourOrder := map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	fmt.Printf("Part 1: %d\n", part1(robotProgram, colourOrder))
	fmt.Printf("Part 2: %d\n", part2(robotProgram, colourOrder))
}
