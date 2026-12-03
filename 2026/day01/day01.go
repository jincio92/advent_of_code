package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

func main() {
	file, err := os.Open("2026/day01/day01.input")
	if err != nil {
		println(err)
		panic(err)
	}
	scanner := bufio.NewScanner(file)
	scanner.Err()

	record := map[string]int{}
	for scanner.Scan() {
		row := scanner.Text()
		// value, err := strconv.Atoi(row)
		// if err != nil {
		// 	panic(err)
		// }

		record[row]++
	}

	keys := make([]string, 0, len(record))

	for key := range record {
		keys = append(keys, key)
	}

	sort.Slice(keys, func(i, j int) bool {
		return record[keys[i]] > record[keys[j]]
	})

	common := 1
	least := 1
	for i, key := range keys {
		fmt.Printf("%s, %d\n", key, record[key])
		if i < 3 {
			value, err := strconv.Atoi(key)
			if err != nil {
				panic(err)
			}
			common = common * value
		}
		if i > len(keys)-4 {
			value, err := strconv.Atoi(key)
			if err != nil {
				panic(err)
			}
			least = least * value
		}
	}

	fmt.Printf("common %d\n", common)
	fmt.Printf("least %d\n", least)
}
