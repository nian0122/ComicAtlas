package application

import (
	"context"
	"strings"

	"comicatlas.local/backend/internal/modules/anime/domain"
)

func validProgressReference(sourceID, rawURL string) bool {
	return strings.TrimSpace(sourceID) != "" && len(sourceID) <= 200 &&
		strings.TrimSpace(rawURL) != "" && strings.TrimSpace(rawURL) == rawURL && len(rawURL) <= maxMediaURLBytes
}

// QueryProgress 按作品键返回已保存的全部剧集进度；无记录返回空数组。
func (service *Service) QueryProgress(ctx context.Context, sourceID, rawURL string) ([]domain.ProgressItem, error) {
	if !validProgressReference(sourceID, rawURL) {
		return nil, domain.NewError(domain.ErrValidation, "动漫进度查询参数无效", nil)
	}
	store, err := service.requireParityStore()
	if err != nil {
		return nil, err
	}
	items, err := store.ListProgress(ctx, sourceID, domain.WorkKey(sourceID, rawURL))
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []domain.ProgressItem{}
	}
	return items, nil
}

// SaveProgress 校验来源存在、作品快照存在与进度数值后幂等保存单集进度。
func (service *Service) SaveProgress(ctx context.Context, input domain.ProgressInput) (domain.ProgressItem, error) {
	if !validProgressReference(input.SourceID, input.URL) {
		return domain.ProgressItem{}, domain.NewError(domain.ErrValidation, "动漫进度参数无效", nil)
	}
	item, err := domain.NormalizeProgress(input)
	if err != nil {
		return domain.ProgressItem{}, err
	}
	store, err := service.requireParityStore()
	if err != nil {
		return domain.ProgressItem{}, err
	}
	if _, _, err = service.resolveSource(ctx, input.SourceID); err != nil {
		return domain.ProgressItem{}, err
	}
	workKey := domain.WorkKey(input.SourceID, input.URL)
	if _, err = store.GetWork(ctx, input.SourceID, workKey); err != nil {
		return domain.ProgressItem{}, err
	}
	item.SourceID = input.SourceID
	item.WorkKey = workKey
	item.UpdatedAt = service.timestamp()
	if err = store.SaveProgress(ctx, item); err != nil {
		return domain.ProgressItem{}, err
	}
	return item, nil
}
