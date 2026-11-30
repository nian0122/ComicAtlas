// Package actions 定义托盘菜单与编排层共享的回调集合，避免 app 与 tray 相互导入。
package actions

// Actions 是托盘菜单触发的动作。
type Actions struct {
	OpenApp     func()
	OpenAdmin   func()
	OpenDataDir func()
	OpenLogs    func()
	Restart     func()
	Quit        func()
}
