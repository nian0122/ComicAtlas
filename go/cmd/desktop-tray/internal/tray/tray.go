// Package tray 封装 fyne.io/systray，并在 Linux 缺少桌面环境时退化为无托盘模式。
package tray

import (
	"os"
	"runtime"
	"sync"

	"fyne.io/systray"

	"comicatlas.local/desktop-tray/internal/tray/actions"
)

const tooltip = "ComicAtlas"

// Tray 是系统托盘适配器；icon 由入口包嵌入后传入。
type Tray struct {
	icon     []byte
	quitCh   chan struct{}
	quitOnce sync.Once

	mu        sync.Mutex
	callbacks actions.Actions
	ready     bool
}

// New 创建托盘；icon 为空时不设置图标。
func New(icon []byte) *Tray {
	return &Tray{icon: icon, quitCh: make(chan struct{})}
}

// SetActions 注入菜单回调。
func (t *Tray) SetActions(callbacks actions.Actions) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.callbacks = callbacks
}

// Quit 请求退出；在托盘尚未就绪时只记录，就绪后再退出事件循环。
func (t *Tray) Quit() {
	t.quitOnce.Do(func() { close(t.quitCh) })

	t.mu.Lock()
	ready := t.ready
	t.mu.Unlock()
	if ready {
		systray.Quit()
	}
}

// Run 在当前 goroutine 运行托盘；无桌面环境时改为等待 Quit。
func (t *Tray) Run(onReady, onExit func()) {
	if NoTrayFallback() {
		if onReady != nil {
			onReady()
		}
		<-t.quitCh
		if onExit != nil {
			onExit()
		}
		return
	}

	systray.Run(func() {
		t.mu.Lock()
		callbacks := t.callbacks
		t.ready = true
		t.mu.Unlock()

		if len(t.icon) > 0 {
			systray.SetIcon(t.icon)
		}
		systray.SetTooltip(tooltip)
		buildMenu(callbacks)
		if onReady != nil {
			onReady()
		}

		select {
		case <-t.quitCh:
			systray.Quit()
		default:
		}
	}, func() {
		t.mu.Lock()
		t.ready = false
		t.mu.Unlock()
		if onExit != nil {
			onExit()
		}
	})
}

// buildMenu 创建菜单；每个回调都在独立 goroutine 中执行，避免阻塞事件循环。
func buildMenu(callbacks actions.Actions) {
	entries := []struct {
		title  string
		action func()
	}{
		{"打开 ComicAtlas", callbacks.OpenApp},
		{"打开管理", callbacks.OpenAdmin},
		{"打开数据目录", callbacks.OpenDataDir},
		{"查看日志", callbacks.OpenLogs},
		{"重启", callbacks.Restart},
	}
	for _, entry := range entries {
		item := systray.AddMenuItem(entry.title, "")
		action := entry.action
		go handleClicks(item, action)
	}

	systray.AddSeparator()
	quitItem := systray.AddMenuItem("退出", "")
	go handleClicks(quitItem, callbacks.Quit)
}

// handleClicks 持续响应菜单点击。
func handleClicks(item *systray.MenuItem, action func()) {
	for range item.ClickedCh {
		if action == nil {
			continue
		}
		go action()
	}
}

// NoTrayFallback 报告 Linux 是否缺少 DISPLAY/WAYLAND_DISPLAY 而使用无托盘模式。
func NoTrayFallback() bool {
	return runtime.GOOS == "linux" && os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == ""
}
