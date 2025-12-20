package main

import (
	"AoC25/utils"
	"fmt"
	"strings"
)


func FieldInRange (matrix [][]rune, y int, x int) bool {
	return  y >= 0 && y < len(matrix) && x >= 0 && x < len(matrix[y])
}

func Laserbeam(matrix [][]rune, y int, x int) int {
	if !FieldInRange(matrix, y, x) {
		return 0
	} else if matrix[y][x] == '|' {
		return 0
	}else if matrix[y][x] == '^' {
		return Laserbeam(matrix, y, x-1) + Laserbeam(matrix, y, x+1) + 1
	} else {
		matrix[y][x] = '|'
		return Laserbeam(matrix, y+1, x)
	}
}

func CountLaserbeamsInLine (line string) int {
	return strings.Count(line, "|")
}

func main () {

	//input := utils.ReadFileAsString("../challenge.txt")
	input := utils.ReadFileAsString("../test.txt")
	

	lines := utils.SplitDataInLines(input)

	matrix := make([][]rune, len(lines))

	for index, line := range lines {
		matrix[index] = []rune(line)
	}

	locationOfS := strings.Index(lines[0], "S")
	
	counter := Laserbeam(matrix, 1, locationOfS)

	res := 0
	for _, line := range matrix {
		res += CountLaserbeamsInLine(string(line))
	}

	fmt.Println(res)

	fmt.Println(counter)


}
