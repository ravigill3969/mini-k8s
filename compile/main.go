package compile

import (
	"fmt"
	"mini-k8s/utils"
	"os"
	"os/exec"

	"github.com/google/uuid"
)

func Compile(dirPath string) (string, error) {

	tempPath := utils.GetTempStoragePath()

	uniqueID := uuid.New().String()
	tempBin := fmt.Sprintf("./tmp_%s", uniqueID)
	
	fmt.Println(dirPath)

	cmd := exec.Command("go", "build", "-o", tempPath+tempBin, dirPath)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("compiler failed: %v", err)
	}

	return tempPath + tempBin, nil
}
