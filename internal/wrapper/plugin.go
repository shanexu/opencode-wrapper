package wrapper

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/tidwall/jsonc"
)

func resolvePluginName(name string) string {
	switch name {
	case "omo":
		return "oh-my-openagent@latest"
	case "omo-slim", "omos":
		return "oh-my-opencode-slim@latest"
	case "superpowers":
		return "superpowers@git+https://github.com/obra/superpowers.git"
	default:
		return name
	}
}

func UpdatePluginConfig(projectRoot string, plugins []string) {
	resolved := make([]string, len(plugins))
	for i, p := range plugins {
		resolved[i] = resolvePluginName(p)
	}

	opencodeDir := filepath.Join(projectRoot, ".opencode")
	if err := os.MkdirAll(opencodeDir, 0755); err != nil {
		printErrorAndExit("错误：无法创建目录 %s: %v", opencodeDir, err)
	}

	configPath := filepath.Join(opencodeDir, "opencode.json")

	var config map[string]any
	data, err := os.ReadFile(configPath)
	if err != nil {
		if !os.IsNotExist(err) {
			printErrorAndExit("错误：无法读取 %s: %v", configPath, err)
		}
		config = make(map[string]any)
	} else {
		std := jsonc.ToJSON(data)
		if err := json.Unmarshal(std, &config); err != nil {
			printErrorAndExit("错误：无法解析 %s: %v", configPath, err)
		}
	}

	config["plugin"] = resolved

	out, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		printErrorAndExit("错误：无法序列化配置: %v", err)
	}

	tmpPath := configPath + ".tmp"
	if err := os.WriteFile(tmpPath, append(out, '\n'), 0644); err != nil {
		printErrorAndExit("错误：无法写入 %s: %v", tmpPath, err)
	}
	if err := os.Rename(tmpPath, configPath); err != nil {
		os.Remove(tmpPath)
		printErrorAndExit("错误：无法重命名 %s: %v", tmpPath, err)
	}
}

func RemovePluginConfig(projectRoot string) {
	configPath := filepath.Join(projectRoot, ".opencode", "opencode.json")

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			return
		}
		printErrorAndExit("错误：无法读取 %s: %v", configPath, err)
	}

	var config map[string]any
	std := jsonc.ToJSON(data)
	if err := json.Unmarshal(std, &config); err != nil {
		printErrorAndExit("错误：无法解析 %s: %v", configPath, err)
	}

	delete(config, "plugin")

	if len(config) == 0 {
		if err := os.Remove(configPath); err != nil {
			printErrorAndExit("错误：无法删除 %s: %v", configPath, err)
		}
		return
	}

	out, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		printErrorAndExit("错误：无法序列化配置: %v", err)
	}

	tmpPath := configPath + ".tmp"
	if err := os.WriteFile(tmpPath, append(out, '\n'), 0644); err != nil {
		printErrorAndExit("错误：无法写入 %s: %v", tmpPath, err)
	}
	if err := os.Rename(tmpPath, configPath); err != nil {
		os.Remove(tmpPath)
		printErrorAndExit("错误：无法重命名 %s: %v", tmpPath, err)
	}
}
