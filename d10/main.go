package main

import (
	"adventofcode/utils"
	"bufio"
	"fmt"
	"log"
	"strconv"
	"strings"
)

type Position struct {
	row int
	col int
}

func isInBounds(position Position, maxX, maxY int) bool {
	if (position.row < 0 || position.row >= maxX) || (position.col < 0 || position.col >= maxY) {
		return false
	}
	return true
}

func findPath(currentPosition Position, grid [][]int, prev int, visited map[Position]bool) {
	// BASE CASES
	if _, exists := visited[currentPosition]; exists {
		return
	}
	if !isInBounds(currentPosition, len(grid), len(grid[0])) {
		return
	}

	if grid[currentPosition.row][currentPosition.col] == -1 {
		return
	}
	if grid[currentPosition.row][currentPosition.col] != prev+1 {
		return
	}
	if grid[currentPosition.row][currentPosition.col] == 9 {
		visited[currentPosition] = true
		return
	}

	// for each current postion check 4 directions
	//UP
	findPath(Position{currentPosition.row - 1, currentPosition.col}, grid, grid[currentPosition.row][currentPosition.col], visited)
	//DOWN
	findPath(Position{currentPosition.row + 1, currentPosition.col}, grid, grid[currentPosition.row][currentPosition.col], visited)
	// RIGHT
	findPath(Position{currentPosition.row, currentPosition.col + 1}, grid, grid[currentPosition.row][currentPosition.col], visited)
	// LEFT
	findPath(Position{currentPosition.row, currentPosition.col - 1}, grid, grid[currentPosition.row][currentPosition.col], visited)

}

func findStartingPositions(grid [][]int, positionsArr *[]Position) {
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == 0 {
				*positionsArr = append(*positionsArr, Position{i, j})
			}
		}
	}

}

//	directionVectors := [][2]int{
//			{1, 0},  // DOWN
//			{-1, 0}, // UP
//			{0, -1}, // LEFT
//			{0, 1},  // RIGHT
//		}
func main() {
	file := utils.OpenFile("input.txt")
	scanner := bufio.NewScanner(file)
	grid := [][]int{}
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), "")
		intLine := []int{}
		for i := range line {
			if line[i] == "." {
				intLine = append(intLine, -1)
				continue
			}
			converted, _ := strconv.ParseInt(line[i], 10, 64)
			intLine = append(intLine, int(converted))
		}
		grid = append(grid, intLine)

	}
	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading file")
	}
	startingPositions := []Position{}
	findStartingPositions(grid, &startingPositions)

	total := 0
	// CALL FIND PATH FOR 4 DIRECTIONS FROM ALL 0
	for i := range startingPositions {
		startingPos := startingPositions[i]
		visited := make(map[Position]bool)
		// UP
		findPath(Position{startingPos.row - 1, startingPos.col}, grid, grid[startingPos.row][startingPos.col], visited)
		//DOWN
		findPath(Position{startingPos.row + 1, startingPos.col}, grid, grid[startingPos.row][startingPos.col], visited)
		// RIGHT
		findPath(Position{startingPos.row, startingPos.col + 1}, grid, grid[startingPos.row][startingPos.col], visited)
		// LEFT
		findPath(Position{startingPos.row, startingPos.col - 1}, grid, grid[startingPos.row][startingPos.col], visited)
		total += len(visited)
	}

	fmt.Println(total)
}
