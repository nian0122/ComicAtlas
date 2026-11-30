//go:build linux

// Package autostart 管理当前用户登录自启项。
package autostart

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// desktopFileName 是 XDG autostart 目录下的固定文件名。
const desktopFileName = "comicatlas.desktop"

// Enable 写入 XDG autostart 桌面项，使程序在登录时以 --autostart 启动。
func Enable(exePath string) error {
	path, err := desktopPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return fmt.Errorf("创建自启目录 %s 失败：%w", filepath.Dir(path), err)
	}
	contents := "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=ComicAtlas\n" +
		`Exec="` + exePath + `" --autostart` + "\n" +
		"Terminal=false\n" +
		"X-GNOME-Autostart-enabled=true\n"
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		return fmt.Errorf("写入自启文件 %s 失败：%w", path, err)
	}
	return nil
}

// Disable 幂等删除 XDG autostart 桌面项。
func Disable() error {
	path, err := desktopPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("删除自启文件 %s 失败：%w", path, err)
	}
	return nil
}

// Enabled 报告 XDG autostart 桌面项是否存在。
func Enabled() (bool, error) {
	path, err := desktopPath()
	if err != nil {
		return false, err
	}
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("读取自启文件 %s 失败：%w", path, err)
	}
	return true, nil
}

// desktopPath 返回 ${XDG_CONFIG_HOME:-~/.config}/autostart/comicatlas.desktop。
func desktopPath() (string, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("定位用户配置目录失败：%w", err)
	}
	return filepath.Join(configDir, "autostart", desktopFileName), nil
}
