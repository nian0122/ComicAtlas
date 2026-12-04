//go:build windows

// Package console 让 GUI 子系统的托盘在命令行模式下复用控制台，并在常驻启动时不显示窗口。
package console

import (
	"os"
	"syscall"

	"golang.org/x/sys/windows"
)

// attachParentProcess 对应 Win32 的 ATTACH_PARENT_PROCESS。
const attachParentProcess = ^uint32(0)

var (
	kernel32          = windows.NewLazySystemDLL("kernel32.dll")
	procAttachConsole = kernel32.NewProc("AttachConsole")
	procFreeConsole   = kernel32.NewProc("FreeConsole")
)

// AttachParent 把当前进程附加到父进程的控制台；无法附加时返回 false。
func AttachParent() bool {
	return attach(attachParentProcess)
}

// Attach 把当前进程附加到指定进程的控制台；无法附加时返回 false。
func Attach(pid int) bool {
	return attach(uint32(pid))
}

// Detach 分离当前控制台。
func Detach() {
	_, _, _ = procFreeConsole.Call()
}

// BindStdio 在没有可用输出句柄时把标准输出和标准错误绑定到当前控制台。
func BindStdio() {
	if _, err := os.Stdout.Stat(); err == nil {
		return
	}
	output, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0)
	if err != nil {
		return
	}
	os.Stdout = output
	os.Stderr = output
}

// NoWindowSysProcAttr 让子进程在没有控制台窗口的情况下运行。
func NoWindowSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
}

func attach(id uint32) bool {
	result, _, _ := procAttachConsole.Call(uintptr(id))
	return result != 0
}
