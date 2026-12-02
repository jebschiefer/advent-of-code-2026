package day01

import (
	"testing"

	"aoc2026/testing_utils"
	"aoc2026/utils"
)

func TestDay01Part1Sample(t *testing.T) {
	lines := utils.ReadFileToLines("../../inputs/day01_sample.txt")

	got := Day01(lines, Part1)
	expected := 186276
	testing_utils.CompareInts(t, got, expected)
}

func TestDay01Part1(t *testing.T) {
	lines := utils.ReadFileToLines("../../inputs/day01_input.txt")

	got := Day01(lines, Part1)
	expected := 71020800
	testing_utils.CompareInts(t, got, expected)
}

func TestDay01Part2Sample(t *testing.T) {
	lines := utils.ReadFileToLines("../../inputs/day01_sample.txt")

	got := Day01(lines, Part2)
	expected := 193050
	testing_utils.CompareInts(t, got, expected)
}

func TestDay01Part2(t *testing.T) {
	lines := utils.ReadFileToLines("../../inputs/day01_input.txt")

	got := Day01(lines, Part2)
	expected := 31507434
	testing_utils.CompareInts(t, got, expected)
}
