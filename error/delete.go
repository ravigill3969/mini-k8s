package error

import (
	"fmt"
	"os"
	"strings"
)

func DeleteError(component string, err error) {
	fmt.Fprintf(os.Stderr, "Error:[%s] :: %v\n", strings.ToUpper(component), err)
}
