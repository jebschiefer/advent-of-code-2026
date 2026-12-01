package day01

import (
	"aoc2026/utils"
	"cmp"
	"slices"
)

type Pair struct {
	Key   int
	Value int
}

func Day01(lines []string, solve func([]int) int) int {
	numbers := utils.StringsToInts(lines)
	return solve(numbers)
}

func Part1(numbers []int) int {
	counts := map[int]int{}

	for _, number := range numbers {
		counts[number]++
	}

	pairs := []Pair{}

	for key, value := range counts {
		pairs = append(pairs, Pair{Key: key, Value: value})
	}

	slices.SortFunc(pairs, func(a, b Pair) int {
		return cmp.Compare(a.Value, b.Value)
	})

	slices.Reverse(pairs)

	product := 1

	for i := range 3 {
		product *= pairs[i].Key
	}

	return product
}
