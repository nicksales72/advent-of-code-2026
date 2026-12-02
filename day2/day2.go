package main

import (
	"fmt"
	"os"
)

func part1() int {
	data, _ := os.ReadFile("input.txt")
	m := map[string]int{"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}

	distance := 0
	current_colour := "r"
	for _, value := range data {
		program_input := string(value)
		if m[current_colour] < m[program_input] {
			distance += (m[program_input] - m[current_colour])
		} else if m[program_input] < m[current_colour] {
			difference := m[current_colour] - m[program_input]
			distance += (6 - difference)
		} else {
			distance += 6
		}
		current_colour = program_input
	}

	return distance
}

func main() {
	fmt.Println(part1())
}
