package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"syscall"

	"github.com/shanexu/opencode-wrapper/internal/wrapper"
)

func main() {
	pa := wrapper.ParseArgs(os.Args[1:])

	if pa.ShowHelp {
		fmt.Print(wrapper.HelpText)
		os.Exit(0)
	}

	root, detectedMarkers := wrapper.FindProjectRoot()
	if root == "" {
		fmt.Fprintln(os.Stderr, "错误：未找到项目根目录。")
		os.Exit(1)
	}

	if pa.DebugMode {
		if _, err := os.Stat(root); err == nil {
			printDebugInfo(root, detectedMarkers)
			fmt.Print("按回车键继续...")
			reader := bufio.NewReader(os.Stdin)
			reader.ReadString('\n')
		} else {
			fmt.Fprintf(os.Stderr, "警告：路径不存在或已变化：%s\n", root)
		}
	}

	homeDir, _ := os.UserHomeDir()
	absRoot, _ := filepath.Abs(root)
	absHome, _ := filepath.Abs(homeDir)
	if absRoot == absHome && !pa.AllowHomeRoot {
		fmt.Fprintf(os.Stderr, "错误：项目根目录是 home 目录 (%s)，这通常不被允许。\n", homeDir)
		fmt.Fprintln(os.Stderr, "如确实需要，可使用 --allow-home-root 参数。")
		os.Exit(1)
	}

	evaledWd, _ := filepath.EvalSymlinks(wrapper.Getwd())
	evaledRoot, _ := filepath.EvalSymlinks(root)
	if evaledRoot != evaledWd {
		os.Chdir(root)
	}

	if pa.OmoValue != "" {
		wrapper.SetupOmoConfig(root, pa.OmoValue)
	}

	if pa.OmoSlimValue != "" {
		os.Setenv("OH_MY_OPENCODE_SLIM_PRESET", pa.OmoSlimValue)
	}

	if pa.EditorValue != "" {
		os.Setenv("EDITOR", pa.EditorValue)
	}

	if len(pa.Plugins) > 0 && pa.NoPlugin {
		fmt.Fprintln(os.Stderr, "错误：--no-plugin 和 --plugin 不能同时使用")
		os.Exit(1)
	}

	if len(pa.Plugins) > 0 {
		wrapper.UpdatePluginConfig(root, pa.Plugins)
	} else if pa.NoPlugin {
		wrapper.RemovePluginConfig(root)
	}

	var cmd []string
	if pa.PortPresent {
		cmd = append([]string{"opencode"}, pa.Remaining...)
	} else {
		port, err := wrapper.GetFreePort()
		if err != nil {
			fmt.Fprintf(os.Stderr, "错误：无法获取空闲端口: %v\n", err)
			os.Exit(1)
		}
		cmd = append([]string{"opencode", "--port", strconv.Itoa(port)}, pa.Remaining...)
	}

	opencodePath, err := exec.LookPath("opencode")
	if err != nil {
		fmt.Fprintln(os.Stderr, "错误：无法执行 'opencode'，请确认文件存在且可执行。")
		os.Exit(1)
	}

	err = syscall.Exec(opencodePath, cmd, os.Environ())
	if err != nil {
		fmt.Fprintf(os.Stderr, "执行命令时发生错误: %v\n", err)
		os.Exit(1)
	}
}

func printDebugInfo(root string, markers []string) {
	fmt.Fprintf(os.Stderr, "\n=== 项目根目录：%s ===\n", root)
	if len(markers) > 0 {
		fmt.Fprintln(os.Stderr, "检测到的特征:")
		sorted := make([]string, len(markers))
		copy(sorted, markers)
		sort.Strings(sorted)
		for _, m := range sorted {
			fmt.Fprintf(os.Stderr, "  - %s\n", m)
		}
	}
}
