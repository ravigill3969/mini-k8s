package error

import (
	"fmt"
	"os"
	"strings"
)

func NetworkError(err error, str string) {
	fmt.Fprintf(os.Stderr, "Error:[%s] :: %v\n", strings.ToUpper(str), err)
}
