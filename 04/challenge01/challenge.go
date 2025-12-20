package main

import (
	"AoC25/utils"
	"fmt"
)

func CheckRow (grid [][]rune, x int, y int) int {
	if y < 0 || y >= len(grid) {
		return 0
	}
	counter := 0
	for i := -1; i <= 1; i++ {
		field := x + i
		if field < 0 || field >= len(grid[y]) {
			continue
		}
		if grid[y][field] == '@' {
			counter ++
		}
	}
	return counter
}

func countAdjacentRoles (grid [][]rune, x int, y int) bool {
	counter := -1
	for i := -1; i <= 1; i++ {
		counter += CheckRow(grid, x, y+i)
	}
	return counter < 4
}

func main () {
	//input := utils.ReadFileAsString("../test.txt")

	input := utils.ReadFileAsString("../challenge.txt")
	strLines := utils.SplitDataInLines(input)

	lines := make([][]rune, 0)

	for _,line := range strLines {
		lines = append(lines, []rune(line))
	}

	res := 0
	modified := true

	for modified {
		modified = false
		modifyCopy := make([][]rune, len(lines))
		copy(modifyCopy, lines)
	for i := 0; i < len(lines); i++ {
		for j := 0; j < len(lines[i]); j++ {
			if lines[i][j] == '@' {
				if countAdjacentRoles(lines, j, i) {
					res ++
					modified = true
					//fmt.Println(i, j)
					modifyCopy[i][j] = 'x'
				}
			}
		}
	}
	lines = modifyCopy
}

	fmt.Println(res)
}
