package host

import (
	"io"
	"net/url"
	"time"

	"comicatlas.local/backend/internal/modules/sources/domain"
)

// LaunchRequest 是启动宿主子进程所需的绝对路径与令牌。
type LaunchRequest struct {
	JarPath           string
	JavaPath          string
	DataDirectory     string
	Token             string
	Proxy             *url.URL
	ChallengeSolver   *url.URL
	ChallengeTimeout  time.Duration
	ChallengeFallback bool
}

// Process 是宿主子进程的最小接口；由 platform/process 实现。
type Process interface {
	Stdout() io.ReadCloser
	Stderr() io.Reader
	Wait() error
	Stop() error
}

// Launcher 启动宿主子进程；测试可注入假实现。
type Launcher interface {
	Start(request LaunchRequest) (Process, error)
}

// Error 是宿主协议返回的明确错误。
type Error struct {
	Status  int
	Code    string
	Message string
}

type handshake struct {
	Protocol int `json:"protocol"`
	Port     int `json:"port"`
}

type protocolError struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type sourcePayload struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
}

type packagePayload struct {
	PackageName  string          `json:"packageName"`
	VersionName  string          `json:"versionName"`
	VersionCode  int64           `json:"versionCode"`
	ExtensionAPI string          `json:"extensionApi"`
	SignerSHA256 string          `json:"signerSha256"`
	Sources      []sourcePayload `json:"sources"`
}

type workPayload struct {
	URL         string   `json:"url"`
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	Description string   `json:"description"`
	Status      int      `json:"status"`
	Cover       string   `json:"thumbnail"`
	Genres      []string `json:"genres"`
}

type searchPayload struct {
	Items   []workPayload `json:"items"`
	HasNext bool          `json:"hasNext"`
}

type filtersPayload struct {
	Filters []domain.SourceFilter `json:"filters"`
}

type preferencesPayload struct {
	Items []domain.SourcePreference `json:"items"`
}

type loginCookiesPayload struct {
	Domain string `json:"domain"`
	Count  int    `json:"count"`
}

type chapterPayload struct {
	URL        string  `json:"url"`
	Name       string  `json:"name"`
	UploadDate int64   `json:"uploadDate"`
	Number     float64 `json:"number"`
}

type chaptersPayload struct {
	Items []chapterPayload `json:"items"`
}

type pagePayload struct {
	Index  int    `json:"index"`
	URL    string `json:"url"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type pagesPayload struct {
	Items []pagePayload `json:"items"`
}
