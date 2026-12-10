package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	input, _ := os.ReadFile("2026/day05/day05.input")
	buttons := strings.Split(string(input), " ")
	combinations := map[string][]string{}

	for _, v1 := range buttons {
		tempComb := []string{v1}

		for _, v2 := range buttons {
			tempComb2 := append(tempComb, v2)
			for _, v3 := range buttons {
				tempComb3 := append(tempComb2, v3)
				key := resolveCombo(tempComb3)
				combinations[key] = tempComb3
			}
		}
	}

	sum := 0
	for k := range combinations {
		keyVal, err := strconv.Atoi(k)
		if err != nil {
			panic(err)
		}
		sum += keyVal
		// fmt.Printf("%v - %v\n", k, v)
	}
	fmt.Printf("sum part1: %v\n", sum)

	limitless("0", buttons)
	sum = 0
	for k := range values {
		keyVal, err := strconv.Atoi(k)
		if err != nil {
			panic(err)
		}
		sum += keyVal
	}
	fmt.Printf("sum part2: %v\n", sum)
}

var values = map[string]int{}

func limitless(current string, buttons []string) {

	for _, v := range buttons {
		newVal := applyButton(current, v)
		if len(newVal) < 5 && values[newVal] == 0 {
			values[newVal] = 1
			limitless(newVal, buttons)
		}
	}
}

func resolveCombo(buttons []string) string {
	current := "0"
	current = applyButton(current, buttons[0])
	fmt.Printf("1: %v, %v\n", current, buttons[0])
	current = applyButton(current, buttons[1])
	fmt.Printf("1: %v, %v\n", current, buttons[1])
	current = applyButton(current, buttons[2])
	fmt.Printf("1: %v, %v\n", current, buttons[2])
	return current
}

func applyButton(current string, button string) string {
	if button[0] == '[' && button[2] == ']' {
		if current == "0" {
			return string(button[1])
		} else {
			return current + string(button[1])
		}
	} else if button[1] == '*' {
		if current != "0" {
			currentVal, err := strconv.Atoi(current)
			if err != nil {
				panic(err)
			}
			buttonVal, err := strconv.Atoi(string(button[2]))
			return strconv.Itoa(buttonVal * currentVal)
		}
	} else if button[1] == '/' {
		if current != "0" {
			currentVal, err := strconv.Atoi(current)
			if err != nil {
				panic(err)
			}
			buttonVal, err := strconv.Atoi(string(button[2]))
			return strconv.Itoa(currentVal / buttonVal)
		}
	} else if button[2] == '-' {
		return strings.ReplaceAll(current, string(button[1]), string(button[4]))
	} else if button == "[oct]" {
		currentVal, err := strconv.Atoi(current)
		if err != nil {
			panic(err)
		}
		return strconv.FormatInt(int64(currentVal), 8)
	} else if button == "[bksp]" {
		if len(current) == 1 {
			return "0"
		} else {
			return current[:len(current)-1]
		}
	}
	return "0"
}
