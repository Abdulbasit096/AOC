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
	count := 0
	for i := 0; i < len(lines); i++ {
		row := lines[i]
		for j := 0; j < len(row); j++ {
			if lines[i][j] == "A" {
				if i >= 1 && i < len(lines)-1 && j >= 1 && j < len(row)-1 {
					TL := lines[i-1][j-1]
					TR := lines[i-1][j+1]
					BL := lines[i+1][j-1]
					BR := lines[i+1][j+1]

					pair1Valid := (TL == "M" && BR == "S") || (TL == "S" && BR == "M")
					pair2Valid := (TR == "M" && BL == "S") || (TR == "S" && BL == "M")

					if pair1Valid && pair2Valid {
						count++
					}

				}
			}

		}
	}
	fmt.Println(count)

}
