package wrapper

import (
	"fmt"
	"os"
)

var exitFunc = os.Exit

func printErrorAndExit(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	exitFunc(1)
}
