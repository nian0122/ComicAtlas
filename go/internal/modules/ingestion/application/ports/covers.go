package ports

import "context"

type CoverGenerator interface {
	GenerateCover(context.Context, string) error
}

// CoverEnsurer 确保导入后的作品有封面；已有封面时不覆盖当前选择。
type CoverEnsurer interface {
	EnsureCover(context.Context, string) error
}
