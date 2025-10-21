package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {

	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(file)
	var lines [][]string
	for scanner.Scan() {
		line := strings.Split(strings.TrimSpace(scanner.Text()), "")
		lines = append(lines, line)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}
	directions := [][2]int{
		{-1, 0},  // UP
		{1, 0},   // DOWN
		{0, -1},  // LEFT
		{0, 1},   // RIGHT
		{-1, -1}, // UP-LEFT
		{-1, 1},  // UP-RIGHT
		{1, -1},  // DOWN-LEFT
		{1, 1},   // DOWN-RIGHT
	}
	count := 0
	for i := 0; i < len(lines); i++ {
		row := lines[i]
		for j := 0; j < len(row); j++ {
			if lines[i][j] == "X" {
				for _, dir := range directions {
					dx := dir[0]
					dy := dir[1]

					newRow := i + (3 * dx)
					newCol := j + (3 * dy)
					if newRow >= 0 && newCol >= 0 && newRow < len(lines) && newCol < len(row) {
						if lines[i+(1*dx)][j+(1*dy)] == "M" {
							if lines[i+(2*dx)][j+(2*dy)] == "A" {
								if lines[i+(3*dx)][j+(3*dy)] == "S" {
									count++
								}
							}
						}
					}

				}
			}

		}
	}
	fmt.Println(count)

}
