package main

import (
	"AoC25/utils"
	"fmt"
	"math"
	"sort"
	"strings"
)

type Coordinates struct {
	x, y int
}

func main() {

	input := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitDataInLines(input)

	length := len(lines)
	listOfCoordinates := make([]*Coordinates, length)

	for index, line := range lines {
		splittedLine := strings.Split(line, ",")
		x, y := utils.ConvertToInteger(splittedLine[0]), utils.ConvertToInteger(splittedLine[1])
		listOfCoordinates[index] = &Coordinates{x, y}
	}

	results := make([]int, int(float64(length-1)/2*float64(length)))
	indexCounter := 0

	for index, coordinates := range listOfCoordinates {
		for i := index + 1; i < len(listOfCoordinates); i++ {
			height := int(math.Abs(float64(coordinates.x-listOfCoordinates[i].x))) + 1
			width := int(math.Abs(float64(coordinates.y-listOfCoordinates[i].y))) + 1
			results[indexCounter] = height * width
			indexCounter++
		}
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i] > results[j]
	})

	fmt.Println(results[:20])

	fmt.Println()
}
