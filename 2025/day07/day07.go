package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func main() {

	file, err := os.Open("2025/day07/day07.input")
	if err != nil {
		println(err)
		panic(err)
	}
	defer file.Close()
	lines := [][]byte{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		row := slices.Clone(scanner.Bytes())
		if slices.Index(row, "^"[0]) >= 0 || slices.Index(row, "S"[0]) >= 0 {
			lines = append(lines, row)
		}

	}
	for _, v := range lines {
		println(string(v))
	}
	// PartOne(lines)
	PartTwo(lines)
}

func PartOne(lines [][]byte) {
	count := 0
	for j, lin := range lines {
		if j == len(lines)-2 {
			break
		}
		for i := 0; i < len(lin); i++ {
			switch lin[i] {
			case "S"[0]:
				lines[j+1][i] = "|"[0]
			case "|"[0]:
				if lines[j+1][i] == "^"[0] {
					count++
					lines[j+1][i-1] = "|"[0]
					lines[j+1][i] = "^"[0]
					lines[j+1][i+1] = "|"[0]
				} else {
					lines[j+1][i] = "|"[0]
				}
			case "."[0]:
				if lines[j+1][i] == "^"[0] {
					lines[j+1][i] = "^"[0]
				} else if lines[j+1][i] == "|"[0] {
				} else {
					lines[j+1][i] = "."[0]
				}
			}
		}
		fmt.Printf("reada: %v\n", string(lin))
		fmt.Printf("partial: %v\n", string(lines[j+1]))
	}

	final := string(lines[len(lines)-1])
	fmt.Printf("partOne: %v, count: %v \n", final, count)
}

var passed map[string]int

func PartTwo(lines [][]byte) {
	passed = map[string]int{}
	timelines := 1
	timelines = checkPath(lines, 0, slices.Index(lines[0], "S"[0]))
	fmt.Printf("partTwo: %v \n", timelines)
}

func checkPath(lines [][]byte, row int, index int) int {
	if row == len(lines)-1 {
		return 1
	}
	if passed[fmt.Sprintf("row%vIndex%v", row, index)] != 0 {
		return passed[fmt.Sprintf("row%vIndex%v", row, index)]
	}
	var time int
	if lines[row+1][index] == "^"[0] {
		time = checkPath(lines, row+1, index-1)
		time += checkPath(lines, row+1, index+1)
	} else {
		time = checkPath(lines, row+1, index)
	}
	passed[fmt.Sprintf("row%vIndex%v", row, index)] = time
	return time
}
