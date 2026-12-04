// Package backend 负责启动、监管并停止 ComicAtlas 后端子进程。
package backend

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"comicatlas.local/desktop-tray/internal/config"
	"comicatlas.local/desktop-tray/internal/ports"
)

const (
	// defaultShutdownTimeout 是优雅停止后端的默认等待时间。
	defaultShutdownTimeout = 15 * time.Second
	// readyTimeout 是等待后端健康检查通过的最长时间。
	readyTimeout   = 180 * time.Second
	minAllowedPort = 1
	maxAllowedPort = 65535
)

// Options 描述启动后端子进程所需的参数。
type Options struct {
	BinaryPath      string
	WorkDir         string
	LogPath         string
	Env             []string
	ReadingPort     int
	ManagementPort  int
	ManagementBind  string
	ShutdownTimeout time.Duration
}

// Process 是已启动的后端子进程；日志文件由等待协程统一关闭。
type Process struct {
	cmd             *exec.Cmd
	logFile         *os.File
	pid             int
	managementPort  int
	managementBind  string
	shutdownTimeout time.Duration

	done     chan struct{}
	waitErr  error
	waitMu   sync.Mutex
	closeLog sync.Once
	stopMu   sync.Mutex
}

// Start 启动后端子进程，将标准输出和标准错误写入日志文件。
func Start(options Options) (*Process, error) {
	return startWithArgs(options, nil)
}

// startWithArgs 启动后端子进程；args 仅供平台测试注入辅助进程参数。
func startWithArgs(options Options, args []string) (*Process, error) {
	normalized, err := normalizeOptions(options)
	if err != nil {
		return nil, err
	}

	logDirectory := filepath.Dir(normalized.LogPath)
	if err := os.MkdirAll(logDirectory, 0o750); err != nil {
		return nil, fmt.Errorf("创建日志目录 %s 失败: %w", logDirectory, err)
	}
	logFile, err := os.OpenFile(normalized.LogPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o640)
	if err != nil {
		return nil, fmt.Errorf("打开日志文件 %s 失败: %w", normalized.LogPath, err)
	}

	cmd := newCommand(normalized.BinaryPath, args...)
	cmd.Dir = normalized.WorkDir
	cmd.Env = normalized.Env
	cmd.Stdout = logFile
	cmd.Stderr = logFile
	cmd.SysProcAttr = sysProcAttr()

	if err := cmd.Start(); err != nil {
		_ = logFile.Close()
		return nil, fmt.Errorf("启动后端 %s 失败: %w", normalized.BinaryPath, err)
	}

	process := &Process{
		cmd:             cmd,
		logFile:         logFile,
		pid:             cmd.Process.Pid,
		managementPort:  normalized.ManagementPort,
		managementBind:  normalized.ManagementBind,
		shutdownTimeout: normalized.ShutdownTimeout,
		done:            make(chan struct{}),
	}
	go process.wait()
	return process, nil
}

// normalizeOptions 校验参数并补齐默认值。
func normalizeOptions(options Options) (Options, error) {
	if strings.TrimSpace(options.BinaryPath) == "" {
		return Options{}, fmt.Errorf("后端可执行文件路径不能为空")
	}
	if strings.TrimSpace(options.LogPath) == "" {
		return Options{}, fmt.Errorf("后端日志路径不能为空")
	}
	if options.ReadingPort < minAllowedPort || options.ReadingPort > maxAllowedPort {
		return Options{}, fmt.Errorf("阅读端口 %d 必须在 %d..%d", options.ReadingPort, minAllowedPort, maxAllowedPort)
	}
	if options.ManagementPort < minAllowedPort || options.ManagementPort > maxAllowedPort {
		return Options{}, fmt.Errorf("管理端口 %d 必须在 %d..%d", options.ManagementPort, minAllowedPort, maxAllowedPort)
	}
	if err := config.ValidateBind("管理端", options.ManagementBind); err != nil {
		return Options{}, err
	}
	if options.Env == nil {
		options.Env = os.Environ()
	}
	if options.ShutdownTimeout <= 0 {
		options.ShutdownTimeout = defaultShutdownTimeout
	}
	return options, nil
}

// wait 回收子进程、记录等待错误、关闭日志文件并通知停止完成。
func (p *Process) wait() {
	err := p.cmd.Wait()
	p.waitMu.Lock()
	p.waitErr = err
	p.waitMu.Unlock()
	p.closeLog.Do(func() {
		_ = p.logFile.Close()
	})
	close(p.done)
}

// WaitReady 等待管理端口的健康检查通过。
func (p *Process) WaitReady(ctx context.Context) error {
	return ports.WaitReady(ctx, p.managementBind, p.managementPort, readyTimeout)
}

// PID 返回后端子进程的进程号。
func (p *Process) PID() int {
	return p.pid
}

// Stop 先优雅停止后端，超时后强制结束整个进程树；重复调用安全。
func (p *Process) Stop(ctx context.Context) error {
	p.stopMu.Lock()
	defer p.stopMu.Unlock()

	if p.exited() {
		return nil
	}

	if err := signalGraceful(p.pid); err != nil && !isProcessGone(err) {
		return fmt.Errorf("发送优雅停止信号失败: %w", err)
	}
	if p.waitForExit(ctx) {
		return nil
	}

	if err := forceKill(p.pid); err != nil {
		if p.exited() {
			return nil
		}
		return fmt.Errorf("强制结束后端进程失败: %w", err)
	}

	// 强制结束命令已成功执行，等待等待协程回收进程；回收超时不再视为错误。
	p.waitAfterKill()
	return nil
}

// exited 报告子进程是否已退出。
func (p *Process) exited() bool {
	select {
	case <-p.done:
		return true
	default:
		return false
	}
}

// waitForExit 在停止超时或上下文取消前等待子进程退出。
func (p *Process) waitForExit(ctx context.Context) bool {
	timer := time.NewTimer(p.shutdownTimeout)
	defer timer.Stop()
	select {
	case <-p.done:
		return true
	case <-timer.C:
		return false
	case <-ctx.Done():
		return false
	}
}

// waitAfterKill 在强制结束后等待等待协程完成进程回收。
func (p *Process) waitAfterKill() bool {
	timer := time.NewTimer(p.shutdownTimeout)
	defer timer.Stop()
	select {
	case <-p.done:
		return true
	case <-timer.C:
		return false
	}
}
