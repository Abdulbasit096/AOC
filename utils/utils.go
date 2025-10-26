package utils

import (
	"log"
	"os"
)

func OpenFile(filename string) *os.File {
	file, err := os.Open(filename)
	if err != nil {
		log.Panic("Error opening file")
	}
	return file
}

func IsInBounds(row, col, maxX, maxY int) bool {
	return row >= 0 && row < maxX &&
		col >= 0 && col < maxY
}
