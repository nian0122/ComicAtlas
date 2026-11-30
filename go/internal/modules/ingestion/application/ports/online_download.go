package ports

import (
	"context"

	"comicatlas.local/backend/internal/platform/persistence"
)

// ProgressReporter 把章节下载进度写回任务；实现方负责限定可写状态。
type ProgressReporter interface {
	UpdateProgress(ctx context.Context, taskID, stage string, total, completed int) error
}

// OnlineDownloadRepository 读取映射并在发布事务内写入映射。
type OnlineDownloadRepository interface {
	OnlineRepository
	Publish(action persistence.WriteAction, publish OnlinePublish) persistence.WriteAction
	Noop() persistence.WriteAction
}
