// Package webserve 提供桌面版前端静态托管；默认构建不启用。
package webserve

// Role 表示当前监听的入口角色。
type Role int

const (
	// Reading 是阅读入口，静态资源与阅读 API 共用。
	Reading Role = iota
	// Management 是管理入口，仅绑定回环地址。
	Management
)

const managementEntry = "/manage-entry"
