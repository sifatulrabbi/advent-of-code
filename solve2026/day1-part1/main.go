package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	filePath := "solve2026/day1-part1/input.txt"
	_, err := os.Stat(filePath)
	switch {
	case os.IsNotExist(err):
		log.Fatal("file not found", err)
	}

	f, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}

	text := string(f)
	numbers := []int{}

	for _, v := range strings.Split(text, "\n") {
		if v == "" {
			continue
		}
		if n, err := strconv.Atoi(v); err != nil {
			continue
		} else {
			numbers = append(numbers, n)
		}
	}

	seen := map[int]int{}
	first := mostOccurringNum(numbers, seen)
	seen[first] = 1
	second := mostOccurringNum(numbers, seen)
	seen[second] = 1
	third := mostOccurringNum(numbers, seen)
	seen[third] = 1

	fmt.Println(first, second, third)
	fmt.Println(first * second * third)
}

func mostOccurringNum(numbers []int, seen map[int]int) int {
	finalNum := 0
	prevAppearances := 0

	for i := 0; i < len(numbers); i++ {
		n := numbers[i]
		if _, ok := seen[n]; ok {
			continue
		}
		a := appearances(numbers, n)
		if prevAppearances < a {
			finalNum = n
			prevAppearances = a
		}
	}

	return finalNum
}

func appearances(numbers []int, n int) int {
	c := 0
	for i := 0; i < len(numbers); i++ {
		if numbers[i] == n {
			c += 1
		}
	}
	return c
}
