package wrapper

import (
	"os"
	"strings"
)

// ParsedArgs holds the parsed CLI arguments.
type ParsedArgs struct {
	OmoValue      string
	OmoSlimValue  string
	EditorValue   string
	Plugins       []string
	NoPlugin      bool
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
  --plugin <name>         Set plugin list in opencode.json (can be repeated)
  --no-plugin             Remove all plugins from opencode.json
  --debug                 Print detected project root and wait for Enter
  --allow-home-root       Allow home directory as project root
  --port <port>           Pass explicit port to opencode (auto-allocated if omitted)
  --editor <editor>       Set EDITOR environment variable for opencode
  --wrapper-help          Show this help message

All other arguments (including --help) are passed through to opencode.
`

// ParseArgs parses command-line arguments, extracting wrapper-specific flags
// from the prefix only. Parsing stops at the first non-flag token (subcommand),
// after which all remaining args are passed through to opencode.
func ParseArgs(args []string) ParsedArgs {
	var result ParsedArgs
	i := 0
	for i < len(args) {
		arg := args[i]

		// Stop at -- separator or first non-flag token
		if arg == "--" || !strings.HasPrefix(arg, "-") {
			result.Remaining = append(result.Remaining, args[i:]...)
			break
		}

		switch {
		case arg == "--wrapper-help":
			result.ShowHelp = true
			i++

		case arg == "--omo":
			result.OmoValue = requireValue(args, i, "--omo")
			i += 2
		case strings.HasPrefix(arg, "--omo="):
			result.OmoValue = arg[len("--omo="):]
			i++

		case arg == "--omo-slim":
			result.OmoSlimValue = requireValue(args, i, "--omo-slim")
			i += 2
		case strings.HasPrefix(arg, "--omo-slim="):
			result.OmoSlimValue = arg[len("--omo-slim="):]
			i++

		case arg == "--plugin":
			val := requireValue(args, i, "--plugin")
			result.Plugins = append(result.Plugins, val)
			i += 2
		case strings.HasPrefix(arg, "--plugin="):
			result.Plugins = append(result.Plugins, arg[len("--plugin="):])
			i++

		case arg == "--no-plugin":
			result.NoPlugin = true
			i++

		case arg == "--debug":
			result.DebugMode = true
			i++

		case arg == "--allow-home-root":
			result.AllowHomeRoot = true
			i++

		case arg == "--editor":
			result.EditorValue = requireValue(args, i, "--editor")
			i += 2
		case strings.HasPrefix(arg, "--editor="):
			result.EditorValue = arg[len("--editor="):]
			i++

		case arg == "--port" || strings.HasPrefix(arg, "--port="):
			result.PortPresent = true
			result.Remaining = append(result.Remaining, arg)
			if arg == "--port" && i+1 < len(args) {
				i++
				result.Remaining = append(result.Remaining, args[i])
			}
			i++

		default:
			// Unknown flag: pass through to opencode
			result.Remaining = append(result.Remaining, arg)
			i++
		}
	}
	return result
}

func requireValue(args []string, i int, flag string) string {
	if i+1 >= len(args) {
		printErrorAndExit("错误：%s 需要一个值", flag)
	}
	return args[i+1]
}

// Getwd returns the current working directory or exits on failure.
func Getwd() string {
	dir, err := os.Getwd()
	if err != nil {
		printErrorAndExit("错误：无法获取当前工作目录: %v", err)
	}
	return dir
}
