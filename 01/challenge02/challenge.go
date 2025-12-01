package main

import (
	"AoC25/utils"
	"strings"
	"strconv"
	"fmt"
	"math"
)

func add(current int, add int, counter int) (int, int) {
	current += add % 100
	counter += int(math.Abs(float64((add-(add%100)) / 100)))
	if current > 99 {
		current = current - 100
		counter ++
	} else if current < 0 {
		current = 100 + current
		counter ++
	}

	return current, counter
}

func main() {
	inputString := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitDataInLines(inputString)

	current := 50

	counter := 0

	for _, line := range lines {
		begin := strings.Split(line, "")[0]
		end, _ := strconv.Atoi(strings.Split(line, begin)[1])

		fmt.Println("current: " + strconv.Itoa(current) + ", line: " + line, "counter: ", strconv.Itoa(counter))

		if begin == "L" {
			current, counter = add(current, -end, counter)
		} else if begin == "R" {
			current, counter = add (current, end, counter)
		}

		fmt.Println(current)

	}
	fmt.Println(counter)

}
