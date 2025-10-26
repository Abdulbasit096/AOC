package main

import (
	"adventofcode/utils"
	"bufio"
	"fmt"
	"log"
	"strings"
)

type Region struct {
	letter    string
	area      int
	parameter int
}

type Position struct {
	row int
	col int
}

func createRegion(currentPosition Position, totalVisitedPos *map[Position]bool, currentRegion *Region, grid *[][]string) {

	if !utils.IsInBounds(currentPosition.row, currentPosition.col, len(*grid), len((*grid)[0])) {
		currentRegion.parameter++
		return
	}
	if (*grid)[currentPosition.row][currentPosition.col] != currentRegion.letter {
		currentRegion.parameter++
		return
	}

	if _, exists := (*totalVisitedPos)[currentPosition]; exists {
		return
	}

	currentRegion.area++
	(*totalVisitedPos)[currentPosition] = true
	// UP
	createRegion(Position{currentPosition.row - 1, currentPosition.col}, totalVisitedPos, currentRegion, grid)
	// DOWN
	createRegion(Position{currentPosition.row + 1, currentPosition.col}, totalVisitedPos, currentRegion, grid)
	// LEFT
	createRegion(Position{currentPosition.row, currentPosition.col - 1}, totalVisitedPos, currentRegion, grid)
	// RIGHT
	createRegion(Position{currentPosition.row, currentPosition.col + 1}, totalVisitedPos, currentRegion, grid)
}

// func calcParameter(postions map[Position]bool) int {
// 	uniqueRows := map[int]bool{}
// 	uniqueCols := map[int]bool{}

// 	for pos, _ := range postions {
// 		uniqueRows[pos.row] = true
// 		uniqueCols[pos.col] = true
// 	}

// 	return (2 * len(uniqueRows)) + (2 * len(uniqueCols))

// }

func main() {
	file := utils.OpenFile("input.txt")
	scanner := bufio.NewScanner(file)
	grid := [][]string{}
	for scanner.Scan() {
		grid = append(grid, strings.Split(scanner.Text(), ""))
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("ERROR reading file")
	}
	total := 0
	allVisitedPos := map[Position]bool{}
	for i := range grid {
		for j := range grid[i] {
			if _, visited := allVisitedPos[Position{i, j}]; visited {
				continue
			}
			currentRegion := Region{grid[i][j], 0, 0}
			createRegion(Position{i, j}, &allVisitedPos, &currentRegion, &grid)
			total += (currentRegion.area * currentRegion.parameter)
		}
	}

	fmt.Println(total)

}
