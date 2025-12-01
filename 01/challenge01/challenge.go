package main

import (
	"AoC25/utils"
	"strings"
	"strconv"
	"fmt"
)

func add(current int, add int) int {
	current += add % 100
	if current > 99 {
		current = current - 100
	} else if current < 0 {
		current = 100 + current
	}
	return current
}

func main() {
	inputString := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitDataInLines(inputString)

	current := 50

	counter := 0

	for _, line := range lines {
		begin := strings.Split(line, "")[0]
		end, _ := strconv.Atoi(strings.Split(line, begin)[1])

		fmt.Println("current: " + strconv.Itoa(current) + ", line: " + line)

		if begin == "L" {
			current = add(current, -end)
		} else if begin == "R" {
			current = add (current, end)
		}

		fmt.Println(current)


		if current == 0 {
			counter++
		}

	}
	fmt.Println(counter)

}
