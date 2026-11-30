package domain

import (
	"errors"

	jobsdomain "comicatlas.local/backend/internal/modules/jobs/domain"
)

var (
	ErrLimit            = jobsdomain.NewFailure(jobsdomain.FailureLimit, nil)
	ErrUnsafeSource     = jobsdomain.NewFailure(jobsdomain.FailureSourceUnsafe, nil)
	ErrNoMedia          = jobsdomain.NewFailure(jobsdomain.FailureNoMedia, nil)
	ErrSourceChanged    = jobsdomain.NewFailure(jobsdomain.FailureSourceChanged, nil)
	ErrImage            = jobsdomain.NewFailure(jobsdomain.FailureImage, nil)
	ErrMetadata         = jobsdomain.NewFailure(jobsdomain.FailureMetadata, nil)
	ErrPublishConflict  = jobsdomain.NewFailure(jobsdomain.FailurePublishConflict, nil)
	ErrPublishedChanged = jobsdomain.NewFailure(jobsdomain.FailurePublishedChanged, nil)
	ErrManifest         = jobsdomain.NewFailure(jobsdomain.FailureManifest, nil)
	// ErrOnlineWorkConflict 表示来源作品已绑定其他本地作品，不自动改绑。
	ErrOnlineWorkConflict = errors.New("在线作品已绑定其他本地作品")
	// ErrBoundComicTrashed 表示来源作品的本地绑定已进入回收状态。
	ErrBoundComicTrashed = errors.New("绑定作品已回收")
)

// OnlineWorkConflictError 携带当前绑定目标，供接口与任务失败展示。
type OnlineWorkConflictError struct{ ComicID string }

func (conflict *OnlineWorkConflictError) Error() string {
	return ErrOnlineWorkConflict.Error() + ": " + conflict.ComicID
}

func (conflict *OnlineWorkConflictError) Unwrap() error { return ErrOnlineWorkConflict }
