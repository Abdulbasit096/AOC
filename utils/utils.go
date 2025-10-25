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


