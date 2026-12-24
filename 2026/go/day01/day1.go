package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type ItemFreq struct {
	id   int
	freq int
}

func part1(items []ItemFreq) int {
	// Descending order
	slices.SortFunc(items,
		func(a, b ItemFreq) int {
			// b a order is needed for descending order
			return cmp.Compare(b.freq, a.freq)
		})

	result := 1
	for _, item := range items[:3] {
		result *= item.id
	}

	return result
}

func part2(items []ItemFreq) int {
	// Ascending order
	slices.SortFunc(items,
		func(a, b ItemFreq) int {
			return cmp.Compare(a.freq, b.freq)
		})

	result := 1
	for _, item := range items[:3] {
		result *= item.id
	}

	return result
}

func main() {
	fileData, err := os.ReadFile("input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}

	data := strings.Fields(string(fileData))

	freqMap := make(map[int]int)
	// range provides index and value, _ here ignores the index
	for _, num := range data {
		numInt, err := strconv.Atoi(num)
		if err != nil {
			fmt.Println(err)
			return
		}
		freqMap[numInt]++
	}

	// fmt.Println(freqMap)

	// create slice of struct to be able to sort it
	var items []ItemFreq
	for item_id, item_freq := range freqMap {
		items = append(items, ItemFreq{id: item_id, freq: item_freq})
	}

	fmt.Printf("Part 1: %d\n", part1(items))
	fmt.Printf("Part 2: %d\n", part2(items))
}
