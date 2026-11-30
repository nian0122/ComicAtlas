// Package control 维护托盘运行状态文件，并提供本机回环控制服务与客户端。
package control

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// State 是保存在 <配置根>/runtime/tray.json 的托盘运行状态。
type State struct {
	PID            int    `json:"pid"`
	ControlPort    int    `json:"controlPort"`
	ReadingPort    int    `json:"readingPort"`
	ManagementPort int    `json:"managementPort"`
	BackendPID     int    `json:"backendPid"`
	Version        string `json:"version"`
}

// WriteState 原子写入状态：先写同目录临时文件、同步、关闭，再重命名覆盖目标。
func WriteState(path string, state State) error {
	contents, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("编码运行状态失败: %w", err)
	}
	contents = append(contents, '\n')

	directory := filepath.Dir(path)
	if err := os.MkdirAll(directory, 0o750); err != nil {
		return fmt.Errorf("创建状态目录 %s 失败: %w", directory, err)
	}
	temporary, err := os.CreateTemp(directory, ".tray-*.json")
	if err != nil {
		return fmt.Errorf("创建临时状态失败: %w", err)
	}
	temporaryPath := temporary.Name()
	defer os.Remove(temporaryPath)

	if _, err := temporary.Write(contents); err != nil {
		temporary.Close()
		return fmt.Errorf("写入临时状态失败: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		temporary.Close()
		return fmt.Errorf("同步临时状态失败: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("关闭临时状态失败: %w", err)
	}
	if err := os.Rename(temporaryPath, path); err != nil {
		return fmt.Errorf("替换状态 %s 失败: %w", path, err)
	}
	return nil
}

// ReadState 读取运行状态；文件缺失时返回包装 os.ErrNotExist 的错误。
func ReadState(path string) (State, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return State{}, fmt.Errorf("读取运行状态 %s 失败: %w", path, err)
	}
	var state State
	if err := json.Unmarshal(contents, &state); err != nil {
		return State{}, fmt.Errorf("解析运行状态 %s 失败: %w", path, err)
	}
	return state, nil
}

// RemoveState 删除运行状态；文件已缺失时返回 nil。
func RemoveState(path string) error {
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("删除运行状态 %s 失败: %w", path, err)
	}
	return nil
}
