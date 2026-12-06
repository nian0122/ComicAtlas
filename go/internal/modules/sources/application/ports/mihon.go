package ports

import (
	"context"
	"errors"

	"comicatlas.local/backend/internal/modules/sources/domain"
)

// MihonHost 是宿主客户端在 sources 模块内的消费面：进程生命周期、包管理与扩展调用。
type MihonHost interface {
	Start(ctx context.Context) error
	Healthy(ctx context.Context) bool
	Protocol() int
	InstallPackage(ctx context.Context, record domain.MihonExtension) (domain.MihonPackage, error)
	RemovePackage(ctx context.Context, digest string) error
	Search(ctx context.Context, sourceID, keyword string, page int, filters []domain.FilterChange) (domain.MihonSearchPage, error)
	Filters(ctx context.Context, sourceID string) ([]domain.SourceFilter, error)
	Browse(ctx context.Context, sourceID, section string, page int) (domain.MihonSearchPage, error)
	Detail(ctx context.Context, sourceID, workURL string) (domain.MihonWork, error)
	Chapters(ctx context.Context, sourceID, workURL string) ([]domain.MihonChapter, error)
	Pages(ctx context.Context, sourceID, workURL, chapterURL string) ([]domain.MihonPage, error)
	OpenPage(ctx context.Context, sourceID, workURL, chapterURL string, index int) (domain.MihonPageStream, error)
	OpenImage(ctx context.Context, sourceID, rawURL string) (domain.MihonPageStream, error)
}

// MihonCatalog 读取单个扩展仓库目录。
type MihonCatalog interface {
	Fetch(ctx context.Context, repositoryURL string) (domain.MihonRepositoryCatalog, error)
}

// MihonPackageFetcher 下载并校验 APK 文件，返回本地路径与 SHA-256。
// repositoryURL 是条目所属仓库，用于限定安装链路的下载主机。
type MihonPackageFetcher interface {
	Download(ctx context.Context, rawURL, repositoryURL string) (path, sha256 string, err error)
}

// MihonInstallTasks 受理安装任务，避免 sources 模块依赖 jobs。
type MihonInstallTasks interface {
	CreateInstall(ctx context.Context, packageName string, versionCode int64) (taskID string, err error)
}

// ExtensionStore 持久化扩展安装记录、来源状态与仓库记录。
type ExtensionStore interface {
	SaveExtension(ctx context.Context, extension domain.MihonExtension) error
	RemoveExtension(ctx context.Context, packageName string) error
	ListExtensions(ctx context.Context) ([]domain.MihonExtension, error)
	SetSourceEnabled(ctx context.Context, sourceID string, enabled bool) error
	ListRepositories(ctx context.Context) ([]domain.MihonRepository, error)
	AddRepository(ctx context.Context, repository domain.MihonRepository) error
	RemoveRepository(ctx context.Context, url string) error
	SaveRepositoryFingerprint(ctx context.Context, url, fingerprint string) error
}

// ErrExtensionNotFound 表示来源状态不存在。
var ErrExtensionNotFound = errors.New("扩展来源不存在")

// ErrRepositoryNotFound 表示扩展仓库记录不存在。
var ErrRepositoryNotFound = errors.New("扩展仓库不存在")
