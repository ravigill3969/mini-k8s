package storage

import (
	"encoding/json"
	"fmt"
	"mini-k8s/parser"
	"mini-k8s/storage/model"
	"mini-k8s/utils"
	"os"

	"github.com/google/uuid"
)

func MoveToVault(tempPath string) (string, string, error) {
	id := uuid.New().String()
	finalPath := fmt.Sprintf("%s%s.bin", utils.GetBinStoragePath(), id)

	err := os.Rename(tempPath, finalPath)

	if err != nil {
		return "", "", fmt.Errorf("Move failed: %v", err)
	}

	err = os.Chmod(finalPath, 0755)

	if err != nil {
		return "", "", fmt.Errorf("Permission fix failed: %v", err)
	}

	return finalPath, id, nil
}

func RecordInJson(newEntry model.ServiceEntry) error {
	filename := utils.GetEntryJSONPath()
	var registry model.Registry

	data, err := os.ReadFile(filename)

	if err == nil {
		json.Unmarshal(data, &registry)
	}

	registry.Services = append(registry.Services, newEntry)

	updatedData, err := json.MarshalIndent(registry, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, updatedData, 0644)
}

func LoadAllJSONEntries() ([]byte, error) {
	file := utils.GetEntryJSONPath()
	data, err := os.ReadFile(file)

	return data, err
}

func WriteMultipleEntriesInJSONEntry(data model.Registry) {
	path := utils.GetEntryJSONPath()
	file, err := os.OpenFile(path, os.O_RDWR|os.O_TRUNC, 0644)

	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}

	defer file.Close()

	encoder := json.NewEncoder(file)

	encoder.SetIndent("", "  ")

	err = encoder.Encode(data)
	if err != nil {
		fmt.Println("Error writing to file:", err)
		return
	}
}

func BinLocationFromContainerID(containerID string) (string, bool) {
	rawData, err := LoadAllJSONEntries()
	if err != nil {
		fmt.Println("Error: Reading file :: ", err)
		return "", false
	}
	data := parser.BytesToString(rawData)

	jsonData, err := parser.ConvertToJSON[model.Registry](data)

	if err != nil {
		fmt.Println("Error: Parsing JSON :: ", err)
		return "", false
	}

	var path string

	for _, e := range jsonData.Services {
		if e.ID == containerID {
			path = e.BinaryPath
			break
		}

	}

	return path, true
}
