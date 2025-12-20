package main

import (
	"AoC25/utils"
	"fmt"
)


func FieldInRange (matrix [][]int, y int, x int) bool {
	return  y >= 0 && y < len(matrix) && x >= 0 && x < len(matrix[y])
}

func Laserbeam(counterMatrix [][]int) {
	for y, line := range counterMatrix {
		for x, num := range line {
			if !FieldInRange(counterMatrix, y, x) || num == 0 {
				continue
			} else if num >= 1 && FieldInRange(counterMatrix, y+1, x) && counterMatrix[y+1][x] != -1{
				counterMatrix[y+1][x] += num

			} else if num == -1 {
				if FieldInRange(counterMatrix, y, x-1) {
					counterMatrix[y][x-1] += counterMatrix[y-1][x]
					if FieldInRange(counterMatrix, y+1, x-1) {
						counterMatrix[y+1][x-1] += counterMatrix[y-1][x]
					}
				}
				if FieldInRange(counterMatrix, y, x+1) {
					counterMatrix[y][x+1] += counterMatrix[y-1][x]
				}
			}
		}
	}
}


func main () {

	input := utils.ReadFileAsString("../challenge.txt")
	//input := utils.ReadFileAsString("../test.txt")
	
	

	lines := utils.SplitDataInLines(input)

	matrix := make([][]rune, len(lines))

	counterMatrix := make([][]int, len(lines))

	for index, line := range lines {
		matrix[index] = []rune(line)
		counterMatrix[index] = make([]int, len(matrix[index]))
		for charIdx, char := range matrix[index] {
			if char == 'S' {
				counterMatrix[index][charIdx] = 1
			} else if char == '^' {
				counterMatrix[index][charIdx] = -1
			}
		}
	}

	
	
	// count the paths with every split + the one initial beam :)
	Laserbeam(counterMatrix)

	counter := 0

	fmt.Println("\n\nresult:")
	for _, line := range counterMatrix {
		fmt.Println(line)
	}

	for _, count := range counterMatrix[len(counterMatrix)-1] {
		counter += count
	}

	fmt.Println(counter)


}
