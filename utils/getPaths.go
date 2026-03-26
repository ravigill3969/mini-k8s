package utils

import (
	"os"
	"path/filepath"
)

func GetRootPath() string {
	ex, _ := os.Executable()
	_ = filepath.Dir(ex)

	cwd, _ := os.Getwd()
	return cwd
}

func GetTempStoragePath() string {

	tempPath := GetRootPath() + "/storage/temp/"

	return tempPath
}

func GetBinStoragePath() string {
	binPath := GetRootPath() + "/storage/bin/"

	return binPath
}

func GetEntryJSONPath() string {
	entryJSONPath := GetRootPath() + "/storage/entry.json"

	return entryJSONPath
}
