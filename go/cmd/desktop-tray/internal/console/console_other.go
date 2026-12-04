//go:build !windows

package console

import "syscall"

// AttachParent 在非 Windows 平台无需附加控制台。
func AttachParent() bool { return false }

// Attach 在非 Windows 平台无需附加控制台。
func Attach(pid int) bool { return false }

// Detach 在非 Windows 平台无需处理。
func Detach() {}

// BindStdio 在非 Windows 平台无需处理。
func BindStdio() {}

// NoWindowSysProcAttr 在非 Windows 平台无需隐藏控制台。
func NoWindowSysProcAttr() *syscall.SysProcAttr { return nil }
