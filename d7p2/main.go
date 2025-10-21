package main

import (
	"adventofcode/utils"
	"bufio"
	"fmt"
	"log"
	"strconv"
	"strings"
)

func getCombos(str string, perm string, length int, results *[]string) {
	if len(perm) == length {
		*results = append(*results, perm)
		return
	}
	for i := 0; i < len(str); i++ {
		getCombos(str, perm+string(str[i]), length, results)
	}
}

func getResult(nums []int64, instruction string) int64 {
	result := nums[0]

	for i := 0; i < len(instruction); i++ {
		if string(instruction[i]) == "+" {
			result += nums[i+1]
		} else if string(instruction[i]) == "x" {
			result *= nums[i+1]
		} else if string(instruction[i]) == "|" {
			result, _ = strconv.ParseInt(strconv.Itoa(int(result))+strconv.Itoa(int(nums[i+1])), 10, 64)
		}
	}
	return result
}

func main() {
	file := utils.OpenFile("input.txt")
	OPERATORS := "+x|"
	scanner := bufio.NewScanner(file)
	eqs := [][]int64{}
	for scanner.Scan() {
		line := scanner.Text()
		numsStr := strings.Split(strings.Join(strings.Split(line, ":"), ""), " ")
		numsInt := []int64{}
		for _, num := range numsStr {
			n, _ := strconv.ParseInt(num, 10, 64)
			numsInt = append(numsInt, n)
		}

		eqs = append(eqs, numsInt)

	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading file")
	}
	var total int64 = 0
	for _, eq := range eqs {
		result := eq[0]
		eq = eq[1:]
		if len(eq) == 2 {
			if result == eq[0]+eq[1] {
				total += result
			} else if result == (eq[0] * eq[1]) {
				total += result

			} else if strconv.Itoa(int(result)) == (strconv.Itoa(int(eq[0])) + strconv.Itoa(int(eq[1]))) {
				total += result
			}

			// MUL
		} else {
			instructions := []string{}
			getCombos(OPERATORS, "", (len(eq) - 1), &instructions)
			for _, instruction := range instructions {
				if result == getResult(eq, instruction) {
					total += result
					break
				}
			}
		}

	}

	fmt.Println(total)

}
