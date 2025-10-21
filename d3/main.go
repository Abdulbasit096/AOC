package main

import (
	"fmt"
	"log"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal("Error opening file")
	}
	line := string(file)

	re, err := regexp.Compile(`do\(\)|don't\(\)|mul\((\d+),(\d+)\)`)
	if err != nil {
		log.Fatal("Wrong regexp")
	}
	var total int64 = 0
	matches := re.FindAllStringSubmatch(line, -1)
	enabled := true
	for _, match := range matches {
		instruction := match[0]
		if instruction == "do()" {
			enabled = true
		} else if instruction == "don't()" {
			enabled = false
		} else if strings.HasPrefix(instruction, "mul") && enabled {
			first, _ := strconv.ParseInt(match[1], 10, 64)
			second, _ := strconv.ParseInt(match[2], 10, 64)
			total += first * second
		} 

	}

	fmt.Println(total)

}
