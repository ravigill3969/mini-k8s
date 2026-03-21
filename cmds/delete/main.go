package delete

import (
	"fmt"
	"mini-k8s/error"
	"mini-k8s/parser"
	"mini-k8s/storage"
	"mini-k8s/storage/model"
	"mini-k8s/utils"
)

// delete cmd -delete=all -delete={id}
func DeleteCmd(cmd string) {

	rawData, err := storage.LoadAllJSONEntries()

	if err != nil {
		error.DeleteError("Reading JSON file", err)
		return
	}

	if len(cmd) == 36 {
		fmt.Println("deleting container with id " + cmd)
		DeleteContainerWithID(cmd, rawData)
		return
	}

	if cmd == "all" {
		fmt.Println("deleting all containers")
		DeleteAllBinFiles()
		return
	}

	if cmd == "help" {
		help()
		return
	}

	if cmd == "" {
		fmt.Println("run -delete=help for list of cmds")
		return
	}

	fmt.Println("-delete=" + cmd + " " + "doesnot exist")
	fmt.Println("-delete=<choose from following options>")
	help()
}
func DeleteContainerWithID(id string, rawData []byte) {
	// 1. Convert data
	strData := parser.BytesToString(rawData)
	jsonData, err := parser.ConvertToJSON[model.Registry](strData)
	if err != nil {
		error.DeleteError("Reading JSON file", err)
		return
	}

	var survivors []model.ServiceEntry
	found := false

	for _, e := range jsonData.Services {
		if e.ID == id {
			fmt.Println("Initialising delete process")
			utils.DeleteFile(e.BinaryPath, e.ID)
			found = true
			continue
		}

		fmt.Println(e.ID)
		survivors = append(survivors, e)
	}

	if !found {
		fmt.Println("Container ID not found: " + id)
		return
	}

	jsonData.Services = survivors

	storage.WriteMultipleEntriesInJSONEntry(jsonData)
	fmt.Println("Registry updated.")
}

func DeleteAllBinFiles() {
	binPath := utils.GetBinStoragePath()
	utils.DeleteAllFiles(binPath)
}

func help() {
	fmt.Println("run -delete=<container id> ---to delete specific container---")
	fmt.Println("run -delete=all            ---to delete all the containers---")
	fmt.Println("run -delete=help           ---for help---")
}
