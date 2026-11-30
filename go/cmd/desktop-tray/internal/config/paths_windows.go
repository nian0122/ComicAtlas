//go:build windows

package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// ConfigRoot 返回固定配置根：%LOCALAPPDATA%\ComicAtlas。
func ConfigRoot() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return "", fmt.Errorf("LOCALAPPDATA 未设置，无法定位配置根")
	}
	return filepath.Join(base, "ComicAtlas"), nil
}

// DefaultDataRoot 返回默认数据根：<配置根>\library。
func DefaultDataRoot() (string, error) {
	root, err := ConfigRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "library"), nil
}
