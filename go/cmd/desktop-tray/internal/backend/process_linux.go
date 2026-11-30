//go:build linux

package backend

import (
	"errors"
	"os/exec"
	"syscall"
)

// sysProcAttr 让后端运行在独立进程组中，便于按组结束后端及其子进程。
func sysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true}
}

// newCommand 构造启动后端的命令。
func newCommand(binaryPath string, args ...string) *exec.Cmd {
	return exec.Command(binaryPath, args...)
}

// signalGraceful 向整个进程组发送 SIGTERM。
func signalGraceful(pid int) error {
	return syscall.Kill(-pid, syscall.SIGTERM)
}

// forceKill 向整个进程组发送 SIGKILL。
func forceKill(pid int) error {
	return syscall.Kill(-pid, syscall.SIGKILL)
}

// isProcessGone 判断错误是否表示目标进程已不存在。
func isProcessGone(err error) bool {
	return errors.Is(err, syscall.ESRCH)
}
