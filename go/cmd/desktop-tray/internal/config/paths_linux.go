//go:build linux

package config

import (
	"fmt"
	"os"
	"path/filepath"
)

// ConfigRoot 返回配置根：托盘程序所在目录（安装目录）。
func ConfigRoot() (string, error) {
	executable, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("定位程序路径失败: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(executable); err == nil {
		executable = resolved
	}
	return filepath.Dir(executable), nil
}

// DefaultDataRoot 返回默认数据根：<安装目录>/library。
func DefaultDataRoot() (string, error) {
	root, err := ConfigRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "library"), nil
}
