package wrapper

import (
	"fmt"
	"os"
	"path/filepath"
)

func SetupOmoConfig(projectRoot string, omoValue string) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		printErrorAndExit("错误：无法获取 home 目录: %v", err)
	}
	source := filepath.Join(homeDir, ".config", "opencode", "oh-my-openagent.jsonc."+omoValue)

	if _, err := os.Stat(source); os.IsNotExist(err) {
		printErrorAndExit("错误：配置文件不存在: %s", source)
	}

	opencodeDir := filepath.Join(projectRoot, ".opencode")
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
