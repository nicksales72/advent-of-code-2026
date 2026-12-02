package main

import (
	"fmt"
	"os"
)

func part1(data []byte, colourOrder map[string]int) int {
	distance := 0
	currentColour := "r"

	for _, value := range data {
		programInput := string(value)
		if colourOrder[currentColour] < colourOrder[programInput] {
			distance += (colourOrder[programInput] - colourOrder[currentColour])
		} else if colourOrder[programInput] < colourOrder[currentColour] {
			difference := colourOrder[currentColour] - colourOrder[programInput]
			distance += (6 - difference)
		} else {
			distance += 6
		}
		currentColour = programInput
	}

	return distance
}

func part2(data []byte, colourOrder map[string]int) int {
	m := make(map[string]int)

	for _, value := range data {
		m[string(value)]++
	}

	distance := 0
	currentColour := "r"

	abs := func(x int) int {
		if x < 0 {
			return -x
		}
		return x
	}

	// optimal order: r -> v -> b -> g -> y -> o
	for _, colour := range []string{"r", "v", "b", "g", "y", "o"} {
		if m[colour] <= 0 {
			continue
		} else if colour == "r" {
			distance += 6 * m["r"]
		} else {
			totalDifference := 6 - abs(colourOrder[colour]-colourOrder[currentColour])%4 // mod 4 for v - r
			distance += totalDifference + 6*(m[colour]-1)
			currentColour = colour
		}
	}

	return distance
}

func main() {
	data, _ := os.ReadFile("input.txt")
	colourOrder := map[string]int{"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}
	fmt.Println(part1(data, colourOrder))
	fmt.Println(part2(data, colourOrder))
}
