package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

func checkLine(line []string) bool {
	isIncreasing := true
	isSafe := true
	for i := 0; i < len(line)-1; i++ {
		first, _ := strconv.ParseInt(line[i], 10, 64)
		second, _ := strconv.ParseInt(line[i+1], 10, 64)
		if i == 0 {
			if first > second {
				isIncreasing = false
			} else {
				isIncreasing = true
			}
		}

		if isIncreasing && second < first {
			isSafe = false
			break
		}

		if !isIncreasing && first < second {
			isSafe = false
			break
		}

		diff := int64(math.Abs(float64(first - second)))
		if diff != 1 && diff != 2 && diff != 3 {
			isSafe = false
			break
		}

	}
	return isSafe
}
func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal("Error opening the file")
	}
	scanner := bufio.NewScanner(file)

	if err := scanner.Err(); err != nil {
		log.Panic("Error reading the file")
	}
	safe_reports := 0
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), " ")
		isSafe := checkLine(line)
		if !isSafe {
			for i := 0; i < len(line); i++ {
				new_line := make([]string,len(line)-1)
				copy(new_line,line[0:i])
				copy(new_line[i:],line[i+1:])
				isSafe = checkLine(new_line)
				if isSafe {
					break
				}
			}
		}
		if isSafe {
			safe_reports += 1
		}

	}

	fmt.Println(safe_reports)

}
