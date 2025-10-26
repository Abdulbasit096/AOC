package main

import (
	"adventofcode/utils"
	"bufio"
	"fmt"
	"log"
	"strconv"
	"strings"
)

func countDigits(num int) int {
	if num == 0 {
		return 1
	}
	digits := 0
	for num != 0 {
		num /= 10
		digits++
	}
	return digits
}

func main() {

	file := utils.OpenFile("input.txt")
	scanner := bufio.NewScanner(file)
	NUM_OF_BLINKS := 75
	nums := map[int]int{}

	for scanner.Scan() {
		line := strings.Split(scanner.Text(), " ")
		for _, num := range line {
			converted, _ := strconv.ParseInt(num, 10, 64)
			nums[int(converted)] += 1
		}
	}

	fmt.Println(nums)
	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading file")
	}

	for j := 0; j < NUM_OF_BLINKS; j++ {
		tempMap := map[int]int{}
		for k, v := range nums {
			if k == 0 {
				tempMap[1] += v
			} else {
				digits := countDigits(k)
				if digits%2 == 0 {
					strNum := strconv.Itoa(k)
					mid := len(strNum) / 2
					firstStone, _ := strconv.ParseInt(strNum[0:mid], 10, 64)
					secondStone, _ := strconv.Atoi(strNum[mid:])
					tempMap[int(firstStone)] += v
					tempMap[int(secondStone)] += v
				} else {
					tempMap[k*2024] += v
				}
			}

		}
		// fmt.Printf("After %v Blinks: %v\n", j+1, tempMap)
		nums = tempMap
	}
	total := 0
	for _, v := range nums {
		total += v
	}

	fmt.Println(total)

}
