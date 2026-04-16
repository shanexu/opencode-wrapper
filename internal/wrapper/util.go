package wrapper

import (
	"fmt"
	"os"
)

// printErrorAndExit prints a formatted error message to stderr and exits with code 1.
func printErrorAndExit(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
