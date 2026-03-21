package utils

import (
	"fmt"
	"os"
)

func EmptyFile(path string) {
	err := os.Truncate(path, 0)

	if err != nil {
		fmt.Printf("Could not empty file: %v\n", err)
		return
	}

	fmt.Printf("File %s is now empty.\n", path)
}
