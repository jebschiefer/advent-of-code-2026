package day02

import (
	"aoc2026/testing_utils"
	"aoc2026/utils"
	"testing"
)

func TestDay02Part1Sample(t *testing.T) {
	got := Day02("obbvb", Part1)
	expected := 16
	testing_utils.CompareInts(t, got, expected)

	got = Day02("roygbv", Part1)
	expected = 11
	testing_utils.CompareInts(t, got, expected)

	got = Day02("vbgyor", Part1)
	expected = 30
	testing_utils.CompareInts(t, got, expected)

	got = Day02("vvvvvv", Part1)
	expected = 35
	testing_utils.CompareInts(t, got, expected)
}

func TestDay02Part1(t *testing.T) {
	input := utils.ReadFile("../../inputs/day02_input.txt")

	got := Day02(input, Part1)
	expected := 3840
	testing_utils.CompareInts(t, got, expected)
}
