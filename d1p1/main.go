package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal("Error reading file")
	}
	defer file.Close()
	// contents := make([]string, 1)
	scanner := bufio.NewScanner(file)
	var distance int64 = 0
	contents_one := make([]int64, 10)
	contents_two := make([]int64, 10)
	for scanner.Scan() {
		content := scanner.Text()
		arr := strings.Split(content, " ")
		first, err := strconv.ParseInt(arr[0], 10, 64)
		if err != nil {
			log.Panic("Error convering l1")
		}
		second, err := strconv.ParseInt(arr[len(arr)-1], 10, 64)
		if err != nil {
			log.Panic("Error convering l1")
		}
		contents_one = append(contents_one, first)
		contents_two = append(contents_two, second)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error scanning file")
	}

	slices.Sort(contents_one)
	slices.Sort(contents_two)

	for i := 0; i < len(contents_one); i++ {
		distance += int64(math.Abs(float64(contents_one[i] - contents_two[i])))
	}

	fmt.Println(distance)

}
