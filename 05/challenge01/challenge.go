package main

import (
	"AoC25/utils"
	"fmt"
	"strconv"
	"strings"
)

func convertToIntArray (stringArray []string) []int {
    var nums = []int{}

    for _, i := range stringArray {
        j, err := strconv.Atoi(i)
        if err != nil {
            panic(err)
        }
        nums = append(nums, j)
    }
    return nums
}

func isNumInRange (num int, numRange string) bool {
		splittedRange := strings.Split(numRange, "-")
		firstNum, _ := strconv.Atoi(splittedRange[0])
		endNum, _ := strconv.Atoi(splittedRange[1])
		if num < firstNum || num > endNum {
			return false
		}
		return true
}

func main () {
	//input := utils.ReadFileAsString("../test.txt")


	input := utils.ReadFileAsString("../challenge.txt")

	splittedContent := utils.SplitStringAt(input, "\n\n")

	validRanges, actualIds := utils.SplitDataInLines(splittedContent[0]), convertToIntArray(utils.SplitDataInLines(splittedContent[1]))
	counter := 0

	for _, id:= range actualIds {
		for _, numRange := range validRanges{
			if isNumInRange(id, numRange) {
				counter++
				break
			}
		}
	}

	fmt.Println(counter)
	
}
