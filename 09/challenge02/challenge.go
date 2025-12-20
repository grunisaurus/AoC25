package main

import (
	"AoC25/utils"
	"fmt"
	"math"
	"strings"
)

type Coordinates struct {
	x, y int
}

func Inside(grid [][]uint8, first *Coordinates, second *Coordinates) bool {
	smallerX, smallerY, biggerX, biggerY := first.x, first.y, second.x, second.y
	if biggerX < smallerX {
		smallerX = biggerX
		biggerX = first.x
	}
	if biggerY < smallerY {
		smallerY = biggerY
		biggerY = first.y
	}
	for i := smallerX; i <= biggerX; i++ {
		if grid[smallerY][i] < 1 || grid[biggerY][i] < 1 {
			return false
		}
	}
	for i := smallerY; i <= biggerY; i++ {
		if grid[i][smallerX] < 1 || grid[i][biggerX] < 1 {
			return false
		}
	}

	return true
}

func main() {

	input := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitDataInLines(input)

	length := len(lines)
	listOfCoordinates := make([]*Coordinates, length)

	maxX, maxY := 0, 0

	for index, line := range lines {
		splittedLine := strings.Split(line, ",")
		x, y := utils.ConvertToInteger(splittedLine[0]), utils.ConvertToInteger(splittedLine[1])
		if x > maxX {
			maxX = x
		}
		if y > maxY {
			maxY = y
		}
		listOfCoordinates[index] = &Coordinates{x, y}
	}

	field := make([][]uint8, maxY+1)
	for i := 0; i <= maxY; i++ {
		field[i] = make([]uint8, maxX+1)
	}

	lastCoordinate := listOfCoordinates[length-1]

	for _, coordinate := range listOfCoordinates {
		field[coordinate.y][coordinate.x] = 1
		smallerX, smallerY, biggerX, biggerY := coordinate.x, coordinate.y, lastCoordinate.x, lastCoordinate.y
		if biggerX < smallerX {
			smallerX = biggerX
			biggerX = coordinate.x
		}
		if biggerY < smallerY {
			smallerY = biggerY
			biggerY = coordinate.y
		}

		for y := smallerY; y <= biggerY; y++ {
			for x := smallerX; x <= biggerX; x++ {
				if field[y][x] != 1 {
					field[y][x] = 2
				}
			}
		}
		lastCoordinate = coordinate

	}

	for y, line := range field {
		fill := false
		for x, num := range line {
			if num == 1 {
				fill = true
			} else if num == 2 {
				fill = !fill
			} else if fill {
				field[y][x] = 2
			}
		}
	}

	biggest := 0

	for index, coordinates := range listOfCoordinates {
		for i := index + 1; i < len(listOfCoordinates); i++ {
			height := int(math.Abs(float64(coordinates.x-listOfCoordinates[i].x))) + 1
			width := int(math.Abs(float64(coordinates.y-listOfCoordinates[i].y))) + 1
			result := height * width
			if result > biggest && Inside(field, coordinates, listOfCoordinates[i]) {
				biggest = result
			}
		}
	}

	fmt.Println(biggest)

	fmt.Println()
}
