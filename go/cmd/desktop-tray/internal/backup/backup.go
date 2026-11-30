// Package backup 通过已安装后端生成升级前的 SQLite 一致快照。
package backup

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
)

// Runner 执行外部命令，由调用方注入以便测试。
type Runner interface {
	Run(ctx context.Context, name string, args ...string) error
}

// Snapshot 调用后端的 backup-sqlite 命令，把 dataDir 的一致性快照写入不存在的 destination。
func Snapshot(ctx context.Context, runner Runner, backendBinary, dataDir, destination string) error {
	if !filepath.IsAbs(dataDir) {
		return fmt.Errorf("数据目录 %q 必须为绝对路径", dataDir)
	}
	if !filepath.IsAbs(destination) {
		return fmt.Errorf("快照目标 %q 必须为绝对路径", destination)
	}
	if err := os.MkdirAll(filepath.Dir(destination), 0o750); err != nil {
		return fmt.Errorf("创建快照目录 %s 失败：%w", filepath.Dir(destination), err)
	}
	if err := runner.Run(ctx, backendBinary, "backup-sqlite", "--data-dir", dataDir, "--destination", destination); err != nil {
		return fmt.Errorf("生成 SQLite 快照失败：%w", err)
	}
	return nil
}
