//go:build linux

package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// ConfigRoot 返回固定配置根：${XDG_CONFIG_HOME:-~/.config}/comicatlas。
func ConfigRoot() (string, error) {
	if base := os.Getenv("XDG_CONFIG_HOME"); base != "" {
		return filepath.Join(base, "comicatlas"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("定位用户目录失败: %w", err)
	}
	return filepath.Join(home, ".config", "comicatlas"), nil
}

// DefaultDataRoot 返回默认数据根：${XDG_DATA_HOME:-~/.local/share}/comicatlas。
func DefaultDataRoot() (string, error) {
	if base := os.Getenv("XDG_DATA_HOME"); base != "" {
		return filepath.Join(base, "comicatlas"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("定位用户目录失败: %w", err)
	}
	return filepath.Join(home, ".local", "share", "comicatlas"), nil
}
