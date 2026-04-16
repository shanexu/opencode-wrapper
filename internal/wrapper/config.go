package wrapper

import (
	"os"
	"strings"
)

// ParsedArgs holds the parsed CLI arguments.
type ParsedArgs struct {
	OmoValue      string
	DebugMode     bool
	AllowHomeRoot bool
	PortPresent   bool
	Remaining     []string
}

// ParseArgs parses command-line arguments, extracting wrapper-specific flags
// and collecting remaining args for passthrough to opencode.
func ParseArgs(args []string) ParsedArgs {
	var result ParsedArgs
	i := 0
	for i < len(args) {
		if args[i] == "--omo" && i+1 < len(args) {
			result.OmoValue = args[i+1]
			i += 2
		} else if strings.HasPrefix(args[i], "--omo=") {
			result.OmoValue = args[i][len("--omo="):]
			i++
		} else if args[i] == "--debug" {
			result.DebugMode = true
			i++
		} else if args[i] == "--allow-home-root" {
			result.AllowHomeRoot = true
			i++
		} else if args[i] == "--port" || strings.HasPrefix(args[i], "--port=") {
			result.PortPresent = true
			result.Remaining = append(result.Remaining, args[i])
			if args[i] == "--port" && i+1 < len(args) {
				i++
				result.Remaining = append(result.Remaining, args[i])
			}
			i++
		} else {
			result.Remaining = append(result.Remaining, args[i])
			i++
		}
	}
	return result
}

// Getwd returns the current working directory or exits on failure.
func Getwd() string {
	dir, err := os.Getwd()
	if err != nil {
		printErrorAndExit("错误：无法获取当前工作目录: %v", err)
	}
	return dir
}
