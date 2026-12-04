//go:build windows

package backend

import (
	"fmt"
	"os/exec"
	"strconv"
	"syscall"

	"golang.org/x/sys/windows"

	"comicatlas.local/desktop-tray/internal/console"
)

// sysProcAttr 让后端在无窗口的独立控制台进程组中运行，便于隐藏窗口并单独发送控制事件。
func sysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW}
}

// newCommand 构造启动后端的命令。
func newCommand(binaryPath string, args ...string) *exec.Cmd {
	return exec.Command(binaryPath, args...)
}

// signalGraceful 附加到后端的隐藏控制台并发送 CTRL_BREAK；无法附加时依赖强制结束。
func signalGraceful(pid int) error {
	if !console.Attach(pid) {
		return nil
	}
	defer console.Detach()
	_ = windows.GenerateConsoleCtrlEvent(windows.CTRL_BREAK_EVENT, uint32(pid))
	return nil
}

// forceKill 使用 taskkill 强制结束后端进程树。
func forceKill(pid int) error {
	cmd := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/T", "/F")
	cmd.SysProcAttr = console.NoWindowSysProcAttr()
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("taskkill 失败: %w", err)
	}
	return nil
}

// isProcessGone 在 Windows 上无法可靠判断进程是否消失，交由调用方兜底。
func isProcessGone(error) bool {
	return false
}
