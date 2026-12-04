package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	file, err := os.Open("2026/day03/day03.input")
	if err != nil {
		println(err)
		panic(err)
	}
	scanner := bufio.NewScanner(file)
	scanner.Err()

	grid := [][]string{}
	y := 0
	for scanner.Scan() {
		row := scanner.Bytes()
		grid = append(grid, []string{})
		for _, v := range row {
			grid[y] = append(grid[y], string(v))
		}
		fmt.Printf("%v\n", grid[y])
		y++
	}
	// fmt.Printf("%v", grid)
	sum := 0
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			if grid[y][x] != "#" {
				continue
			}
			delta := len(grid[x]) - x
			if (len(grid) - y) < delta {
				delta = len(grid) - y
			}
			for i := range delta {
				if i == 0 {
					continue
				}
				if findPos(grid, x, y, i) {
					sum++
				}
			}
		}
	}
	square := 0
	for y := 0; y < len(grid); y++ {
		for x := 0; x < len(grid[y]); x++ {
			if grid[y][x] != "#" {
				continue
			}
			deltaX := len(grid[y]) - x
			deltaY := len(grid) - y

			for i := range deltaX {
				if i == 0 {
					continue
				}
				for j := range deltaY {
					if i+j >= deltaY {
						continue
					} else if x-j < 0 {
						continue
					}

					if findSquare2(grid, x, y, i, j) {
						square++
					}
				}
			}
		}
	}

	fmt.Printf("sum %v\n", sum)
	fmt.Printf("square %v\n", square)
}

func findPos(grid [][]string, x int, y int, length int) bool {
	// fmt.Printf("x %v, y: %v, length: %v\n", x, y, length)
	return grid[y+length][x] == "#" && grid[y+length][x+length] == "#" && grid[y][x+length] == "#"
}

func findSquare2(grid [][]string, x, y, deltaX, deltaY int) bool {
	// fmt.Printf("x %v, y: %v, deltaX: %v, deltaY: %v\n", x, y, deltaX, deltaY)
	if grid[y+deltaY][x+deltaX] != "#" {
		return false
	} else if grid[y+deltaY+deltaX][x+deltaX-deltaY] != "#" {
		return false
	} else if grid[y+deltaX][x-deltaY] != "#" {
		return false
	}
	// fmt.Printf("FOUND!")
	return true
}
