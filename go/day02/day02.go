package day02

import (
	"container/ring"
	"strings"
)

func Day02(program string, solve func(*ring.Ring, []string) int) int {
	waypoints := ring.New(6)

	for _, waypoint := range []string{"r", "o", "y", "g", "b", "v"} {
		waypoints.Value = waypoint
		waypoints = waypoints.Next()
	}

	steps := strings.Split(program, "")
	return solve(waypoints, steps)
}

func Part1(waypoints *ring.Ring, steps []string) int {
	distance := 0
	previousStep := "r"

	for _, step := range steps {
		for {
			if waypoints.Value == step && previousStep != step {
				previousStep = waypoints.Value.(string)
				break
			}

			previousStep = waypoints.Value.(string)
			distance++
			waypoints = waypoints.Next()
		}
	}

	return distance
}
