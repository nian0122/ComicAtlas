//go:build windows

// Package autostart 管理当前用户登录自启项。
package autostart

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows/registry"
)

const (
	// valueName 是 Run 键下固定的自启值名称。
	valueName = "ComicAtlas"
	// runKeyPath 是当前用户的登录启动项注册表路径。
	runKeyPath = `Software\Microsoft\Windows\CurrentVersion\Run`
)

// Enable 写入 HKCU Run 项，使程序在登录时以 --autostart 启动。
func Enable(exePath string) error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("打开登录自启注册表项失败：%w", err)
	}
	defer key.Close()
	return enableAt(key, exePath)
}

// Disable 幂等删除登录自启值。
func Disable() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.SET_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("打开登录自启注册表项失败：%w", err)
	}
	defer key.Close()
	return disableAt(key)
}

// Enabled 报告登录自启值是否存在。
func Enabled() (bool, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, runKeyPath, registry.QUERY_VALUE)
	if err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("打开登录自启注册表项失败：%w", err)
	}
	defer key.Close()
	return enabledAt(key)
}

// enableAt 在给定键上写入自启命令；带空格的路径统一加引号。
func enableAt(key registry.Key, exePath string) error {
	value := `"` + exePath + `" --autostart`
	if err := key.SetStringValue(valueName, value); err != nil {
		return fmt.Errorf("写入登录自启注册表值失败：%w", err)
	}
	return nil
}

// enabledAt 在给定键上查询自启值。
func enabledAt(key registry.Key) (bool, error) {
	if _, _, err := key.GetStringValue(valueName); err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("读取登录自启注册表值失败：%w", err)
	}
	return true, nil
}

// disableAt 在给定键上幂等删除自启值。
func disableAt(key registry.Key) error {
	if err := key.DeleteValue(valueName); err != nil && !errors.Is(err, registry.ErrNotExist) {
		return fmt.Errorf("删除登录自启注册表值失败：%w", err)
	}
	return nil
}
