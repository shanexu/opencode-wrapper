package wrapper

import (
	"fmt"
	"os"
	"path/filepath"
)

// SetupOmoConfig creates a symlink from .opencode/oh-my-openagent.jsonc
// to ~/.config/opencode/oh-my-openagent.jsonc.<profile>.
func SetupOmoConfig(omoValue string) {
	source := filepath.Join(os.Getenv("HOME"), ".config", "opencode", "oh-my-openagent.jsonc."+omoValue)

	if _, err := os.Stat(source); os.IsNotExist(err) {
		printErrorAndExit("错误：配置文件不存在: %s", source)
	}

	opencodeDir := filepath.Join(Getwd(), ".opencode")
	if err := os.MkdirAll(opencodeDir, 0755); err != nil {
		printErrorAndExit("错误：无法创建目录 %s: %v", opencodeDir, err)
	}

	linkPath := filepath.Join(opencodeDir, "oh-my-openagent.jsonc")

	info, err := os.Lstat(linkPath)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			os.Remove(linkPath)
		} else {
			fmt.Fprintf(os.Stderr, "错误：%s 已存在且不是软链接，请手动处理后重试。\n", linkPath)
			os.Exit(1)
		}
	}

	if err := os.Symlink(source, linkPath); err != nil {
		printErrorAndExit("错误：无法创建软链接: %v", err)
	}
}
