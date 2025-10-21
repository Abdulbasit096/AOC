package main

import (
	"adventofcode/utils"
	"bufio"
	"fmt"
	"log"
	"strings"
)

type Position struct {
	row int
	col int
}

type State struct {
	position  Position
	direction string
}

func findStartingPos(grid [][]string) (Position, bool) {
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == "^" {
				return Position{i, j}, true
			}
		}
	}
	return Position{}, false
}

func isWithinBound(x, y, boundX, boundY int) bool {
	// for both x and y lower bound is 0

	if x < 0 || x >= boundX {
		return false
	}
	if y < 0 || y >= boundY {
		return false
	}

	return true

}

func simulateGuard(grid [][]string, startingPos Position, changeDirectionsMap map[string]string, directionsMap map[string][]int) bool {
	currentRow, currentCol := startingPos.row, startingPos.col
	currentDirection := "U"
	visitedState := map[State]bool{}
	visitedState[State{startingPos, currentDirection}] = true
	for isWithinBound(currentRow, currentCol, len(grid), len(grid[startingPos.row])) {
		nextMove := directionsMap[currentDirection]
		nextRow, nextCol := (currentRow + nextMove[0]), (currentCol + nextMove[1])

		// check bounds for new co-ordinates
		if !isWithinBound(nextRow, nextCol, len(grid), len(grid[0])) {
			break
		}
		// check obstacle
		if grid[nextRow][nextCol] == "#" {
			// CHANGE DIRECTION
			currentDirection = changeDirectionsMap[currentDirection]
			// Revert back to old position
			// currentRow, currentCol = (currentRow - nextMove[0]), (currentCol - nextMove[1])
			continue
		}
		currentRow, currentCol = nextRow, nextCol
		currentState := State{Position{currentRow, currentCol}, currentDirection}
		if _, exists := visitedState[currentState]; exists {
			return true
		}
		visitedState[currentState] = true
	}
	return false
}

func main() {
	file := utils.OpenFile("input.txt")
	scanner := bufio.NewScanner(file)
	grid := [][]string{}

	for scanner.Scan() {
		line := scanner.Text()
		grid = append(grid, strings.Split(line, ""))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading file")
	}

	visited := map[Position]bool{}
	changeDirectionsMap := map[string]string{"U": "R", "R": "D", "D": "L", "L": "U"}
	directionsMap := map[string][]int{
		"U": {-1, 0},
		"R": {0, 1},
		"D": {1, 0},
		"L": {0, -1},
	}

	startingPos, found := findStartingPos(grid)
	if !found {
		log.Panic("Invalid Input starting Position not found")
	}
	visited[startingPos] = true
	currentDirection := "U"
	currentRow := startingPos.row
	currentCol := startingPos.col

	for isWithinBound(currentRow, currentCol, len(grid), len(grid[startingPos.row])) {
		nextMove := directionsMap[currentDirection]
		currentRow, currentCol = (currentRow + nextMove[0]), (currentCol + nextMove[1])

		// check bounds for new co-ordinates
		if !isWithinBound(currentRow, currentCol, len(grid), len(grid[0])) {
			break
		}
		// check obstacle
		if grid[currentRow][currentCol] == "#" {
			// CHANGE DIRECTION
			currentDirection = changeDirectionsMap[currentDirection]
			// Revert back to old position
			currentRow, currentCol = (currentRow - nextMove[0]), (currentCol - nextMove[1])
			continue
		}
		visited[Position{currentRow, currentCol}] = true
	}
	total := 0
	for pos := range visited {
		if pos == startingPos {
			continue
		}
		grid[pos.row][pos.col] = "#"
		loop := simulateGuard(grid, startingPos, changeDirectionsMap, directionsMap)
		grid[pos.row][pos.col] = "."
		if loop {
			total += 1
		}
	}
	fmt.Println(total)
}
