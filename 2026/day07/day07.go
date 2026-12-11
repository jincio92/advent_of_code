package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Point struct {
	X int
	Y int
}

var points = map[string]string{}

func main() {
	input, _ := os.ReadFile("2026/day07/day07.input")
	instructions := strings.Split(string(input), "\n")

	for _, v := range instructions {
		splits := strings.Split(v, " ")
		points[splits[0]] = v[len(splits[0])+4:]
		if strings.Contains(points[splits[0]], "X") {
			temp := strings.ReplaceAll(points[splits[0]], "-", "?")
			temp = strings.ReplaceAll(temp, "+", "-")
			temp = strings.ReplaceAll(temp, "?", "+")
			temp = strings.ReplaceAll(temp, "X", splits[0])
			points["X"] = temp
		}
	}

	// x, y := solvePosition(points["SHOVEL"])

	// fmt.Printf("SHOVEL is at %v,%v\n", x, y)

	x, y := solvePosition(points["X"])

	fmt.Printf("X is at %v,%v\n", x, y)
}

func solvePosition(instruction string) (int, int) {
	splits := strings.Split(instruction, " ")
	fmt.Printf("%s, %v\n", instruction, splits)
	if splits[0] == "at" {
		coordinates := strings.Split(splits[1], ",")
		x, err := strconv.Atoi(coordinates[0])
		y, err := strconv.Atoi(coordinates[1])
		if err != nil {
			panic(err)
		}
		return x, y
	} else if splits[0] == "between" {
		var x1, y1, x2, y2 int
		if len(points[splits[1]]) > 0 {
			x1, y1 = solvePosition(points[splits[1]])
		} else {
			x1, y1 = reverseBetween(splits[1], instruction)
		}

		if len(points[splits[3]]) > 0 {
			x2, y2 = solvePosition(points[splits[3]])
		} else {
			x2, y2 = reverseBetween(splits[3], instruction)
		}
		return (x1 + x2) / 2, (y1 + y2) / 2

	} else {
		x, y := solvePosition(points[splits[2]])
		deltas := strings.Split(splits[0], ",")
		deltaX, err := strconv.Atoi(deltas[0])
		deltaY, err := strconv.Atoi(deltas[1])
		if err != nil {
			panic(err)
		}
		return x + deltaX, y + deltaY
	}
}

func reverseBetween(point, instruction string) (int, int) {
	temp := strings.Replace(instruction, point+" ", "", 1)
	temp = strings.Replace(temp, "and ", "", 1)
	splits := strings.Split(temp, " ")
	fmt.Printf("X1 is at %v\n", splits[1])
	x1, y1 := solvePosition(points[splits[1]])
	x2, y2 := solvePosition(points[point])

	deltaX := x1 - x2
	deltaY := y1 - y2
	return x1 + (deltaX * 2), y1 + (deltaY * 2)
}
