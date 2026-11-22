package cerrors

import (
	"fmt"
	"os"
)

func ErrorExit(err error) {
	os.Stderr.WriteString(fmt.Sprintf("Quiting error occured: %v", err))
}
