package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	filePath := "solve2026/day2-part1/input.txt"
	_, err := os.Stat(filePath)
	switch {
	case os.IsNotExist(err):
		log.Fatal("file not found", err)
	}

	f, err := os.ReadFile(filePath)
	if err != nil {
		log.Fatal(err)
	}

	program := string(f)
	// program := "vvvvvv"

	// r o y g b v r o y g b v
	// 0 1 2 3 4 5

	// map of all the indexes of the color sequences
	sequenceIdxMap := map[string]int{"r": 0, "o": 1, "y": 2, "g": 3, "b": 4, "v": 5}
	// length of the full sequence
	const sequenceLen = 5

	calcTrailDist := func(a, b string) int {
		x := sequenceIdxMap[a]
		y := sequenceIdxMap[b]

		dist := 0

		// x being larger y means we are moving past one trail sequence thus adding one.
		if x < y {
			dist = y - x
		} else {
			dist = 1 + sequenceLen - x + y
		}

		return dist
	}

	// fmt.Println("r -> v |", calcTrailDist("r", "v"))
	// fmt.Println("r -> o |", calcTrailDist("r", "o"))
	// fmt.Println("g -> v |", calcTrailDist("g", "v"))
	// fmt.Println("b -> r |", calcTrailDist("b", "r"))
	// fmt.Println("b -> y |", calcTrailDist("b", "y"))
	// fmt.Println("o -> y", calcTrailDist("o", "y"))

	totalDist := 0
	prevValue := "r" // the train always starts at `r` regardless of it's given program
	for _, v := range strings.Split(program, "") {
		if !strings.Contains("roygbv", v) {
			continue
		}

		fmt.Printf("%q -> %q | %d\n", prevValue, v, calcTrailDist(prevValue, v))
		totalDist += calcTrailDist(prevValue, v)
		prevValue = v
	}

	fmt.Println(totalDist)
}
