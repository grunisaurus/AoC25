package main

import (
	"AoC25/utils"
	"fmt"
	"strings"
)

type Node struct {
	state            string
	buttonPressCount int
}

func changeState(state string, index int) string {
	returnState := state[:index]
	if state[index] == '.' {
		returnState += "#"
		if index != len(state)-1 {
			returnState += state[index+1:]
		}
		return returnState
	} else {
		returnState += "."
		if index != len(state)-1 {
			returnState += state[index+1:]
		}
		return returnState
	}
}

func applyButtonPress(current string, buttonPress []int) string {
	for _, pressedIndex := range buttonPress {
		current = changeState(current, pressedIndex)
	}
	return current
}

func bfs(resultState string, buttonSchemasAsIntArrays [][]int) int {
	currentState := strings.Repeat(".", len(resultState))

	queue := make([]*Node, 1)
	queue[0] = &Node{currentState, 0}

	for true {
		nextNode := queue[0]
		nodesToAppend := make([]*Node, len(buttonSchemasAsIntArrays))
		for index, buttonSchema := range buttonSchemasAsIntArrays {
			newNodeState := applyButtonPress(nextNode.state, buttonSchema)
			newNodePressCount := nextNode.buttonPressCount + 1
			if newNodeState == resultState {
				return newNodePressCount
			} else {
				nodesToAppend[index] = &Node{newNodeState, newNodePressCount}
			}
		}
		queue = append(queue[1:], nodesToAppend...)
	}
	return 0
}

func convButtonSchemaToIntArray(buttonSchema string) []int {
	withoutParentheses := strings.Split(buttonSchema[1:len(buttonSchema)-1], ",")
	res := make([]int, len(withoutParentheses))
	for index, numAsStr := range withoutParentheses {
		res[index] = utils.ConvertToInteger(numAsStr)
	}
	return res
}

func main() {

	input := utils.ReadFileAsString("../challenge.txt")

	lines := utils.SplitDataInLines(input)

	res := 0

	for _, line := range lines {
		splitted := strings.Split(line, " ")

		indicatorLightDiagram := splitted[0][1 : len(splitted[0])-1]
		buttons := splitted[1 : len(splitted)-1]

		buttonsAsIntArraySchemas := make([][]int, len(buttons))

		for i, button := range buttons {
			buttonsAsIntArraySchemas[i] = convButtonSchemaToIntArray(button)
		}

		res += bfs(indicatorLightDiagram, buttonsAsIntArraySchemas)
	}

	fmt.Println(res)
}
