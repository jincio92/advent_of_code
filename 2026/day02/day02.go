package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	file, err := os.Open("2026/day02/day02.input")
	if err != nil {
		println(err)
		panic(err)
	}
	scanner := bufio.NewScanner(file)
	scanner.Err()
	waypoints := "roygbv"
	for scanner.Scan() {
		row := scanner.Bytes()
		slices.SortFunc(row, func(i, j byte) int {
			if string(i) == "r" {
				return -1
			}
			if string(j) == "r" {
				return 1
			}
			return strings.Index(waypoints, string(j)) - strings.Index(waypoints, string(i))
		})
		current := 0
		distance := 0
		for _, pos := range row {
			letter := string(pos)
			destination := strings.Index(waypoints, letter)
			if current == destination {
				distance += 6
			} else {
				delta := strings.Index(waypoints, letter) - current
				if delta < 0 {
					distance += 6 + delta
				} else {
					distance += delta
				}
				current = strings.Index(waypoints, letter)
			}
		}
		fmt.Printf("distance: %v\n", distance)
	}
}
