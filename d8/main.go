package main

import (
	"adventofcode/utils"
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

type Position struct {
	row int
	col int
}

func checkInBound(x, y, maxX, maxY int) bool {
	if x < 0 || x >= maxX {
		return false
	}
	if y < 0 || y >= maxY {
		return false
	}
	return true
}

func main() {
	file := utils.OpenFile("input.txt")
	scanner := bufio.NewScanner(file)
	grid := [][]string{}
	antenaas := map[string][]Position{}
	anitNodes := map[Position]bool{}
	for scanner.Scan() {
		grid = append(grid, strings.Split(scanner.Text(), ""))
	}

	for i := 0; i < len(grid); i++ {
		for j := 0; j < len(grid[i]); j++ {
			if grid[i][j] != "." {
				antenaas[grid[i][j]] = append(antenaas[grid[i][j]], Position{i, j})
			}
		}
	}
	totalAntenaas := 0
	for _, postions := range antenaas {
		totalAntenaas += len(postions)
		for i := 0; i < len(postions); i++ {
			for j := i + 1; j < len(postions); j++ {
				distanceX := postions[j].row - postions[i].row
				distanceY := postions[j].col - postions[i].col
				firstRow, firstCol := (postions[i].row - distanceX), (postions[i].col - distanceY)
				for checkInBound(firstRow, firstCol, len(grid), len(grid[0])) {
					if grid[firstRow][firstCol] == "." {
						anitNodes[Position{firstRow, firstCol}] = true
						grid[firstRow][firstCol] = "#"
					}
					firstRow -= distanceX
					firstCol -= distanceY
				}
				secondRow, secondCol := (postions[j].row + distanceX), (postions[j].col + distanceY)
				for checkInBound(secondRow, secondCol, len(grid), len(grid[0])) {

					if grid[secondRow][secondCol] == "." {
						anitNodes[Position{secondRow, secondCol}] = true
						grid[secondRow][secondCol] = "#"
					}
					secondRow += distanceX
					secondCol += distanceY
				}

			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading file")
	}

	outputFile, err := os.Create("output.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer outputFile.Close()

	writer := bufio.NewWriter(outputFile)
	for _, row := range grid {
		line := strings.Join(row, "")
		_, err := writer.WriteString(line + "\n")
		if err != nil {
			log.Fatal(err)
		}
	}
	writer.Flush()

	fmt.Println(len(anitNodes) + totalAntenaas)
}
