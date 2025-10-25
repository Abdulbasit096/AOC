package main

import (
	"adventofcode/utils"
	"bufio"
	"fmt"
	"log"
	"strconv"
	"strings"
)


func main() {
	file := utils.OpenFile("input.txt")
	scanner := bufio.NewScanner(file)
	diskmap := []string{}
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), "")
		diskmap = append(diskmap, line...)
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading file")
	}
	fileAndSpaces := []string{}
	currentId := 0
	for i := 0; i < len(diskmap); i++ {
		value, _ := strconv.ParseInt(diskmap[i], 10, 64)
		if i%2 == 0 {
			// file
			for j := 0; j < int(value); j++ {
				fileAndSpaces = append(fileAndSpaces, strconv.Itoa(currentId))
			}
			currentId++
		} else {
			for j := 0; j < int(value); j++ {
				fileAndSpaces = append(fileAndSpaces, "X")
			}
		}
	}

	i, j := 0, len(fileAndSpaces)-1
	for i <= j {
		if fileAndSpaces[i] != "X" {
			i++
			continue
		}
		if fileAndSpaces[j] == "X" {
			j--
			continue
		}

		fileAndSpaces[i], fileAndSpaces[j] = fileAndSpaces[j], fileAndSpaces[i]
		i++
		j--
	}
	

	
	total := 0
	for i, v := range fileAndSpaces {
		if v == "X" {
			break
		}
		intV, _ := strconv.ParseInt(v, 10, 64)
		total += (i * int(intV))
	}

	fmt.Println(total)

}
