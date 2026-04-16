package wrapper

import (
	"os"
	"strings"
)

// ParsedArgs holds the parsed CLI arguments.
type ParsedArgs struct {
	OmoValue      string
	OmoSlimValue  string
	DebugMode     bool
	AllowHomeRoot bool
	PortPresent   bool
	ShowHelp      bool
	Remaining     []string
}

var HelpText = `Usage: opencodew [wrapper options] [-- opencode args]

Wrapper options:
  --omo <profile>         Select oh-my-openagent config profile
  --omo-slim <profile>    Select oh-my-opencode-slim preset via OH_MY_OPENCODE_SLIM_PRESET env
  --debug                 Print detected project root and wait for Enter
  --allow-home-root       Allow home directory as project root
  --port <port>           Pass explicit port to opencode (auto-allocated if omitted)
  --wrapper-help          Show this help message

All other arguments (including --help) are passed through to opencode.
`

// ParseArgs parses command-line arguments, extracting wrapper-specific flags
// and collecting remaining args for passthrough to opencode.
func ParseArgs(args []string) ParsedArgs {
	var result ParsedArgs
	i := 0
	for i < len(args) {
		if args[i] == "--wrapper-help" {
			result.ShowHelp = true
			i++
		} else if args[i] == "--omo" && i+1 < len(args) {
			result.OmoValue = args[i+1]
			i += 2
		} else if strings.HasPrefix(args[i], "--omo=") {
			result.OmoValue = args[i][len("--omo="):]
			i++
		} else if args[i] == "--omo-slim" && i+1 < len(args) {
			result.OmoSlimValue = args[i+1]
			i += 2
		} else if strings.HasPrefix(args[i], "--omo-slim=") {
			result.OmoSlimValue = args[i][len("--omo-slim="):]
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
