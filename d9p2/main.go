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

type Segment struct {
	id     int
	start  int
	length int
}

func main() {
	file := utils.OpenFile("input.txt")
	scanner := bufio.NewScanner(file)
	diskmap := []string{}
	files := []Segment{}
	freeSpaces := []Segment{}
	for scanner.Scan() {
		line := strings.Split(scanner.Text(), "")
		diskmap = append(diskmap, line...)
	}
	if err := scanner.Err(); err != nil {
		log.Fatal("Error reading file")
	}
	currentId := 0
	firstSegmentSize, _ := strconv.ParseInt(diskmap[0], 10, 64)
	currentSegment := Segment{currentId, 0, int(firstSegmentSize)}
	files = append(files, currentSegment)
	currentId++
	for i := 1; i < len(diskmap); i++ {
		value, _ := strconv.ParseInt(diskmap[i], 10, 64)
		if i%2 == 0 {
			newSegment := Segment{currentId, (currentSegment.start + currentSegment.length), int(value)}
			// file
			files = append(files, newSegment)
			currentSegment = newSegment

			currentId++
		} else {
			newSegment := Segment{-1, (currentSegment.start + currentSegment.length), int(value)}
			freeSpaces = append(freeSpaces, newSegment)
			currentSegment = newSegment
		}
	}
	slices.SortFunc(files, func(a, b Segment) int {
		if a.id > b.id {
			return -1
		}
		if a.id < b.id {
			return 1
		}
		return 0
	})

	for i := range files {
		for j := range freeSpaces {
			if files[i].start > freeSpaces[j].start && freeSpaces[j].length >= files[i].length {
				files[i].start = freeSpaces[j].start
				freeSpaces[j].start += files[i].length
				freeSpaces[j].length -= files[i].length
				break
			}
		}
	}

	total := 0
	for _, file := range files {
		start := file.start
		end := (file.length - 1) + start
		for start <= end {
			total += (file.id * start)
			start++
		}
	}
	fmt.Println(total)

}
