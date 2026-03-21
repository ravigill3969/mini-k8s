package utils

import (
	"fmt"
	"mini-k8s/error"
	"os"
)

func DeleteFile(path string, cid string) bool {
	err := os.RemoveAll(path)

	if err != nil {
		error.DeleteError("Error deleting file", err)
		return false
	}

	fmt.Println("Success deleted conatiner: ", cid)
	return true
}
