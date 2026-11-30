package ports

import (
	ingestiondomain "comicatlas.local/backend/internal/modules/ingestion/domain"
)

// OnlinePublish 是发布事务内要写入的来源映射。
type OnlinePublish struct {
	Work    ingestiondomain.OnlineWorkMap
	Chapter ingestiondomain.OnlineChapterMap
}
