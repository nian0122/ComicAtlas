// Package domain 定义书源、扩展与在线阅读的稳定模型。
package domain

import "io"

// MihonPackageSource 是扩展包内的一个来源。
type MihonPackageSource struct {
	ID       int64
	Name     string
	Language string
	BaseURL  string
}

// MihonPackage 是宿主成功加载的扩展包信息。
type MihonPackage struct {
	PackageName  string
	VersionName  string
	VersionCode  int64
	ExtensionAPI string
	SignerSHA256 string
	Sources      []MihonPackageSource
}

// MihonWork 是扩展返回的作品；URL 为扩展内的原始定位。
type MihonWork struct {
	URL         string
	Title       string
	Author      string
	Description string
	Status      int
	Cover       string
	Genres      []string
}

// MihonSearchPage 是一页搜索或浏览结果。
type MihonSearchPage struct {
	Items   []MihonWork
	HasNext bool
}

// MihonChapter 是扩展章节；Number 可能缺失（-1）。
type MihonChapter struct {
	URL        string
	Name       string
	UploadDate int64
	Number     float64
}

// MihonPage 是章节内的一页；URL 可能是临时地址。
type MihonPage struct {
	Index  int
	URL    string
	Width  int
	Height int
}

// MihonPageStream 是取图结果，调用方必须关闭 Content。
type MihonPageStream struct {
	Content     io.ReadCloser
	ContentType string
}

// MihonLoginCookies 是登录 Cookie 导入结果；只回传域名与数量，不回传 Cookie 值。
type MihonLoginCookies struct {
	Domain string
	Count  int
}

// SourcePreference 是扩展声明的来源偏好控件；Value/Default 为 bool、string 或 []string。
type SourcePreference struct {
	Type          string   `json:"type"`
	Key           string   `json:"key"`
	Title         string   `json:"title"`
	Summary       string   `json:"summary"`
	Enabled       bool     `json:"enabled"`
	Visible       bool     `json:"visible"`
	Value         any      `json:"value,omitempty"`
	Default       any      `json:"default,omitempty"`
	Entries       []string `json:"entries,omitempty"`
	EntryValues   []string `json:"entryValues,omitempty"`
	DialogTitle   string   `json:"dialogTitle,omitempty"`
	DialogMessage string   `json:"dialogMessage,omitempty"`
}

// MihonHostStatus 是宿主可用性快照；State 为 ready 以外的值时 Error 说明原因。
type MihonHostStatus struct {
	State    string `json:"state"`
	Error    string `json:"error"`
	Protocol int    `json:"protocol"`
}

// MihonRepositoryStatus 是仓库签名指纹状态；Confirmed 表示确认的指纹与当前目录一致。
type MihonRepositoryStatus struct {
	URL         string `json:"url"`
	Fingerprint string `json:"fingerprint"`
	Confirmed   bool   `json:"confirmed"`
}

// MihonCatalogSource 是目录中的一个来源。
type MihonCatalogSource struct {
	ID       int64
	Name     string
	Language string
	BaseURL  string
}

// MihonCatalogExtension 是目录中的一个扩展包。
type MihonCatalogExtension struct {
	Name         string
	PackageName  string
	VersionName  string
	VersionCode  int64
	ExtensionAPI string
	APKURL       string
	IconURL      string
	Sources      []MihonCatalogSource
}

// MihonCatalog 是仓库元数据与扩展清单。
type MihonCatalog struct {
	Name        string
	Fingerprint string
	Extensions  []MihonCatalogExtension
}

// MihonInstalledSource 是持久化的来源状态。
type MihonInstalledSource struct {
	SourceID string
	Name     string
	Language string
	Enabled  bool
}

// MihonExtension 是持久化的扩展安装记录。
type MihonExtension struct {
	PackageName  string
	VersionName  string
	VersionCode  int64
	ExtensionAPI string
	Fingerprint  string
	APKSHA256    string
	APKPath      string
	InstalledAt  string
	Sources      []MihonInstalledSource
}
