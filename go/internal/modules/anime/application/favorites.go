package application

import (
	"context"
	"errors"
	"strings"

	"comicatlas.local/backend/internal/modules/anime/application/ports"
	"comicatlas.local/backend/internal/modules/anime/domain"
)

func (service *Service) requireParityStore() (ports.ParityStore, error) {
	if service.parityStore == nil {
		return nil, domain.NewError(domain.ErrHostUnavailable, "动漫收藏存储未配置", errors.New("动漫收藏存储未配置"))
	}
	return service.parityStore, nil
}

func (service *Service) availableSources(ctx context.Context) (map[string]bool, error) {
	plugins, err := service.store.ListPlugins(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := service.settingsMap(ctx)
	if err != nil {
		return nil, err
	}
	available := make(map[string]bool)
	for _, plugin := range plugins {
		for _, source := range plugin.Sources {
			if source.ID == "" || source.ProviderKey == "" {
				continue
			}
			available[source.ID] = settingsOrDefault(settings, source.ID).Enabled
		}
	}
	return available, nil
}

func (service *Service) applyFavoriteAvailability(ctx context.Context, views []domain.FavoriteView) error {
	available, err := service.availableSources(ctx)
	if err != nil {
		return err
	}
	for index := range views {
		views[index].SourceAvailable = available[views[index].SourceID]
	}
	return nil
}

// FavoriteList 返回全部动漫收藏视图，按最近收藏优先并附带当前来源可用性。
func (service *Service) FavoriteList(ctx context.Context) ([]domain.FavoriteView, error) {
	store, err := service.requireParityStore()
	if err != nil {
		return nil, err
	}
	views, err := store.ListFavorites(ctx)
	if err != nil {
		return nil, err
	}
	if views == nil {
		views = []domain.FavoriteView{}
	}
	if err = service.applyFavoriteAvailability(ctx, views); err != nil {
		return nil, err
	}
	return views, nil
}

// FavoritePut 调用来源详情验证作品并保存快照，首次收藏建立剧集基线，重复收藏幂等保留基线。
func (service *Service) FavoritePut(ctx context.Context, sourceID, rawURL string) (domain.FavoriteView, error) {
	store, err := service.requireParityStore()
	if err != nil {
		return domain.FavoriteView{}, err
	}
	source, _, err := service.resolveEnabledSource(ctx, sourceID)
	if err != nil {
		return domain.FavoriteView{}, err
	}
	detail, err := service.MediaDetail(ctx, sourceID, rawURL)
	if err != nil {
		return domain.FavoriteView{}, err
	}
	now := service.timestamp()
	workKey := detail.WorkKey
	episodes := make([]domain.FavoriteEpisode, 0, len(detail.Episodes))
	for index, episode := range detail.Episodes {
		episodes = append(episodes, domain.FavoriteEpisode{
			SourceID: sourceID, WorkKey: workKey, EpisodeKey: episode.EpisodeKey, Title: episode.Name,
			Season: episode.Season, Episode: episode.Episode, Ordinal: index,
			Baseline: true, IsNew: false, FirstSeenAt: now,
		})
	}
	latestKey, latestTitle := "", ""
	if len(episodes) > 0 {
		latest := episodes[len(episodes)-1]
		latestKey, latestTitle = latest.EpisodeKey, latest.Title
	}
	favorite := domain.Favorite{
		SourceID: sourceID, WorkKey: workKey, SourceName: source.Name, CreatedAt: now, UpdatedAt: now,
	}
	track := domain.FavoriteTrack{
		SourceID: sourceID, WorkKey: workKey, BaselineDone: true,
		LatestEpisodeKey: latestKey, LatestEpisodeTitle: latestTitle, UpdatedAt: now,
	}
	if _, err = store.AddFavorite(ctx, favorite, track, episodes); err != nil {
		return domain.FavoriteView{}, err
	}
	view, err := store.GetFavoriteView(ctx, sourceID, workKey)
	if err != nil {
		return domain.FavoriteView{}, err
	}
	views := []domain.FavoriteView{view}
	if err = service.applyFavoriteAvailability(ctx, views); err != nil {
		return domain.FavoriteView{}, err
	}
	return views[0], nil
}

func validFavoriteKey(sourceID, workKey string) bool {
	return strings.TrimSpace(sourceID) != "" && len(sourceID) <= 200 && domain.ValidOpaqueKey(workKey)
}

// FavoriteRemove 幂等取消收藏；级联清追踪与已知剧集，保留作品快照与观看进度。
func (service *Service) FavoriteRemove(ctx context.Context, sourceID, workKey string) error {
	if !validFavoriteKey(sourceID, workKey) {
		return domain.NewError(domain.ErrValidation, "动漫收藏参数无效", nil)
	}
	store, err := service.requireParityStore()
	if err != nil {
		return err
	}
	return store.RemoveFavorite(ctx, sourceID, workKey)
}

// FavoriteSeen 把该收藏全部新剧集标记清除；收藏不存在返回未找到。
func (service *Service) FavoriteSeen(ctx context.Context, sourceID, workKey string) error {
	if !validFavoriteKey(sourceID, workKey) {
		return domain.NewError(domain.ErrValidation, "动漫收藏参数无效", nil)
	}
	store, err := service.requireParityStore()
	if err != nil {
		return err
	}
	return store.MarkFavoriteSeen(ctx, sourceID, workKey)
}
