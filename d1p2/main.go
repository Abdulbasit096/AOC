package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal("Error opening the file")
	}

	scanner := bufio.NewScanner(file)

	if err := scanner.Err(); err != nil {
		fmt.Println("Error scanning file")
	}
	contents_two := make([]string, 10)

	var frq = make(map[string]int)
	for scanner.Scan() {
		temp_arr := strings.Split(scanner.Text(), " ")
		frq[temp_arr[0]] = 0
		contents_two = append(contents_two, temp_arr[len(temp_arr)-1])
	}

	for _, v := range contents_two {
		value, ok := frq[v]
		if ok {
			frq[v] = value + 1
		}
	}
	total := 0
	for k, v := range frq {
		if v != 0 {
			k_int, err := strconv.ParseInt(k, 10, 64)
			if err != nil {
				log.Fatal("Error convering key")
			}
			total += (int(k_int) * v)
		}
	}

	fmt.Println(total)
}
