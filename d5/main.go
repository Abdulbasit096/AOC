package main

import (
	"adventofcode/utils"
	"bufio"
	"fmt"
	"log"
	"slices"
	"strconv"
	"strings"
)

func checkOrder(order []string, rules map[string][]string) bool {
	for i := 0; i < len(order); i++ {
		current := order[i]
		for j := i + 1; j < len(order); j++ {
			next := order[j]

			currentRules, currentExists := rules[current]
			if currentExists {
				if !slices.Contains(currentRules, next) {
					if jRules, jExists := rules[next]; jExists {
						if slices.Contains(jRules, current) {
							return false

						}
					}
				}
			} else {
				if jRules, jExists := rules[next]; jExists {
					if slices.Contains(jRules, current) {
						return false

					}
				}

			}
		}
	}
	return true
}

func main() {
	file := utils.OpenFile("input.txt")
	defer file.Close()
	scanner := bufio.NewScanner(file)
	rules := map[string][]string{}
	orders := [][]string{}
	invalidOrders := [][]string{}
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}
		lineParts := strings.Split(line, "|")
		rules[lineParts[0]] = append(rules[lineParts[0]], lineParts[1])
	}

	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading file")
	}

	for scanner.Scan() {
		line := scanner.Text()
		orders = append(orders, strings.Split(line, ","))
	}
	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading file")
	}
	var total int64 = 0
	for _, order := range orders {
		isValidOrder := checkOrder(order, rules)
		// if isValidOrder {
		// 	strInt, _ := strconv.ParseInt(order[len(order)/2], 10, 64)
		// 	total += strInt
		// }

		//P2 LOGIC
		if !isValidOrder {
			invalidOrders = append(invalidOrders, order)
		}
	}

	for _, order := range invalidOrders {
		slices.SortFunc(order, func(a, b string) int {
			aRules, aExists := rules[a]
			bRules, bExists := rules[b]
			if aExists && slices.Contains(aRules, b) {
				return -1
			}

			if bExists && slices.Contains(bRules, a) {
				return 1
			}
			return 0
		})
		isValidOrder := checkOrder(order, rules)
		if isValidOrder {
			strInt, _ := strconv.ParseInt(order[len(order)/2], 10, 64)
			total += strInt
		}
	}

	fmt.Println(total)

}
