package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	input, _ := os.ReadFile("/home/jincio/Projects/advent_of_code/2026/day08/day08.input")
	rows := strings.Split(string(input), "\n")
	firstSplit := strings.Split(rows[0], " ")
	secondSplit := strings.Split(rows[1], " ")
	thirdSplit := strings.Split(rows[2], " ")

	seed := firstSplit[1]
	start, _ := strconv.Atoi(secondSplit[2])
	length, _ := strconv.Atoi(thirdSplit[2])
	start = start + 100000000000000
	totalLength := start + length
	matrix := seed
	for i := 1; len(matrix) < totalLength; i++ {
		if len(matrix) > totalLength {
			break
		}
		substring := []byte(matrix[i-1 : (2*i)-1])
		slices.Reverse(substring)
		matrix = matrix + string(substring)
		fmt.Printf("\rStep %d:", i)
	}

	fmt.Printf("Final %v\n", matrix)
	fmt.Printf("Password: %v\n", matrix[start-1:start+length-1])
}
