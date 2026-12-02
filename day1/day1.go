package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func idMap(input string) map[int]int {
	file, _ := os.Open("input.txt")
	defer file.Close()

	ids := make(map[int]int)
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		id, _ := strconv.Atoi(scanner.Text())
		ids[id]++ // so sick go
	}

	return ids
}

func popID(ids map[int]int, better func(int, int) bool) int {
	var key, count int
	first := true

	for k, v := range ids {
		if first || better(v, count) {
			key, count = k, v
			first = false
		}
	}

	delete(ids, key)
	return key
}

func idProd(ids map[int]int, better func(int, int) bool) int {
	prod := 1

	for range 3 {
		prod *= popID(ids, better)
	}

	return prod
}

func main() {
	ids := idMap("input.txt")

	topProd := idProd(ids, func(a, b int) bool {
		return a > b
	})

	bottomProd := idProd(ids, func(a, b int) bool {
		return a < b
	})

	fmt.Printf("Top 3 Prod: %d\nBottom 3 Prod: %d\n", topProd, bottomProd)
}
