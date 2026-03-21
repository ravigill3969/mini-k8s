package utils

import (
	"fmt"
	"mini-k8s/error"
	"os"
	"path/filepath"
)

func DeleteAllFiles(path string) {
	
	files, err := os.ReadDir(path)

	if err != nil {
		error.DeleteError("Error reading /bim", err)
		return
	}

	for _, file := range files {
		fullPath := filepath.Join(path, file.Name())

		err := os.RemoveAll(fullPath)
		if err != nil {
			error.DeleteError("Error deleting /bin file", err)
			return
		}
	}

	jsonPath := GetEntryJSONPath()

	EmptyFile(jsonPath)

	fmt.Println("All files have been deleted")
}
