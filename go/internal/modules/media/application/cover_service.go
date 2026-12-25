package application

import (
	"context"

	mediaports "comicatlas.local/backend/internal/modules/media/application/ports"
)

type Covers struct {
	repository mediaports.CoverRepository
	files      mediaports.CoverStorage
	frames     mediaports.CoverFrames
	generate   chan struct{}
}

func NewCovers(repo mediaports.CoverRepository, files mediaports.CoverStorage, frames mediaports.CoverFrames) *Covers {
	return &Covers{repository: repo, files: files, frames: frames, generate: make(chan struct{}, 1)}
}

// 仅串行封面选择与封面生成，避免两者同时改写同一封面文件；其他任务不再共享此锁。
func (service *Covers) AcquireFileMutation(ctx context.Context) (func(), error) {
	select {
	case service.generate <- struct{}{}:
		return func() { <-service.generate }, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
