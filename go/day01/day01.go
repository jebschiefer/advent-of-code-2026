package day01

import (
	"aoc2026/utils"
	"cmp"
	"slices"
)

type Pair struct {
	ID    int
	Count int
}

func Day01(lines []string, solve func([]int) int) int {
	numbers := utils.StringsToInts(lines)
	return solve(numbers)
}

func Part1(numbers []int) int {
	pairs := getPairsDesc(numbers)
	return multiply(pairs, 3)
}

func Part2(numbers []int) int {
	pairs := getPairsDesc(numbers)
	slices.Reverse(pairs)

	return multiply(pairs, 3)
}

func getPairsDesc(numbers []int) []Pair {
	counts := map[int]int{}

	for _, number := range numbers {
		counts[number]++
	}

	pairs := []Pair{}

	for key, value := range counts {
		pairs = append(pairs, Pair{ID: key, Count: value})
	}

	slices.SortFunc(pairs, func(a, b Pair) int {
		// Multiply by -1 to order by DESC
		return cmp.Compare(a.Count, b.Count) * -1
	})

	return pairs
}

func multiply(pairs []Pair, count int) int {
	product := 1

	for i := range count {
		product *= pairs[i].ID
	}

	return product
}
