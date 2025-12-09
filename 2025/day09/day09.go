package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	file, err := os.Open("2025/day09/day09.input")
	if err != nil {
		println(err)
		panic(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	pairs := [][]int{}
	for scanner.Scan() {
		row := scanner.Text()
		splitted := strings.Split(row, ",")
		x, err := strconv.Atoi(splitted[0])
		if err != nil {
			panic(err)
		}
		y, err := strconv.Atoi(splitted[1])
		if err != nil {
			panic(err)
		}
		pairs = append(pairs, []int{x, y})
	}

	partOne(pairs)

}

func partOne(pairs [][]int) {
	max := 0
	for i := 0; i < len(pairs)-1; i++ {
		for j := i + 1; j < len(pairs); j++ {
			first := pairs[i]
			second := pairs[j]
			deltaX := first[0] - second[0]
			deltaY := first[1] - second[1]
			if deltaX < 0 {
				deltaX = deltaX * -1
			}
			if deltaY < 0 {
				deltaY = deltaY * -1
			}
			area := (deltaX + 1) * (deltaY + 1)
			if area < 0 {
				area = area * -1
			}
			if area > max {
				max = area
			}
			// fmt.Printf("1: %v,%v, 2: %v,%v, deltaX: %v, deltaY: %v area: %v\n", first[0], first[1], second[0], second[1], deltaX, deltaY, area)
		}
	}
	fmt.Printf("partOne: %v\n", max)
}
