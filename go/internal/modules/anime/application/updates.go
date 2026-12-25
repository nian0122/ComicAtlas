package application

import (
	"context"
	"errors"
	"sync"
	"unicode/utf8"

	"comicatlas.local/backend/internal/modules/anime/domain"
)

const (
	UpdatesDefaultPageSize = 20
	UpdatesMaxPage         = 1000000
	UpdatesMaxPageSize     = 100
	maxFavoriteChecks      = 4
	checkErrorSource       = "来源不可用"
	checkErrorEpisodes     = "剧集列表读取失败"
	checkErrorEmpty        = "来源没有返回剧集"
)

// ErrAllFavoritesCheckFailed 表示本轮检查了收藏但全部失败；明细在各收藏 lastError。
var ErrAllFavoritesCheckFailed = errors.New("全部收藏检查失败")

func truncateEpisodeTitle(title string) string {
	if utf8.RuneCountInString(title) <= domain.MaxEpisodeTitleRunes {
		return title
	}
	runes := []rune(title)
	return string(runes[:domain.MaxEpisodeTitleRunes])
}

// Updates 返回管理端新剧集动态分页，只含尚未看过的 is_new=1 条目。
func (service *Service) Updates(ctx context.Context, page, pageSize int) (domain.UpdatesPage, error) {
	result := domain.UpdatesPage{Items: []domain.UpdateItem{}, Page: page, PageSize: pageSize}
	if page < 1 || page > UpdatesMaxPage || pageSize < 1 || pageSize > UpdatesMaxPageSize {
		return result, domain.NewError(domain.ErrValidation, "分页参数无效", nil)
	}
	store, err := service.requireParityStore()
	if err != nil {
		return result, err
	}
	result, err = store.ListUpdates(ctx, page, pageSize)
	if err != nil {
		return domain.UpdatesPage{}, err
	}
	if result.Items == nil {
		result.Items = []domain.UpdateItem{}
	}
	available, err := service.availableSources(ctx)
	if err != nil {
		return domain.UpdatesPage{}, err
	}
	for index := range result.Items {
		result.Items[index].SourceAvailable = available[result.Items[index].SourceID]
	}
	return result, nil
}

type favoriteSource struct {
	plugin    domain.Plugin
	source    domain.Source
	available bool
}

// CheckFavorites 按最久未检查优先并行检查全部收藏；单收藏失败只写自身安全状态。
func (service *Service) CheckFavorites(ctx context.Context) (int, error) {
	store, err := service.requireParityStore()
	if err != nil {
		return 0, err
	}
	checks, err := store.ListFavoriteChecks(ctx)
	if err != nil {
		return 0, err
	}
	if len(checks) == 0 {
		return 0, nil
	}
	plugins, err := service.store.ListPlugins(ctx)
	if err != nil {
		return 0, err
	}
	settings, err := service.settingsMap(ctx)
	if err != nil {
		return 0, err
	}
	sources := make(map[string]favoriteSource)
	for _, plugin := range plugins {
		for _, source := range plugin.Sources {
			if source.ID == "" || source.ProviderKey == "" {
				continue
			}
			sources[source.ID] = favoriteSource{
				plugin: plugin, source: source, available: settingsOrDefault(settings, source.ID).Enabled,
			}
		}
	}
	jobs := make(chan int)
	var wait sync.WaitGroup
	var mutex sync.Mutex
	failures := 0
	workers := maxFavoriteChecks
	if workers > len(checks) {
		workers = len(checks)
	}
	for range workers {
		wait.Add(1)
		go func() {
			defer wait.Done()
			for index := range jobs {
				if ctx.Err() != nil {
					mutex.Lock()
					failures++
					mutex.Unlock()
					continue
				}
				if err := service.checkFavorite(ctx, store, checks[index], sources); err != nil {
					mutex.Lock()
					failures++
					mutex.Unlock()
				}
			}
		}()
	}
	for index := range checks {
		jobs <- index
	}
	close(jobs)
	wait.Wait()
	if err = ctx.Err(); err != nil {
		return len(checks), err
	}
	if failures > 0 {
		service.logger.Warn("动漫收藏检查部分失败", "checked", len(checks), "failed", failures)
	}
	if failures == len(checks) {
		return len(checks), ErrAllFavoritesCheckFailed
	}
	return len(checks), nil
}

func (service *Service) checkFavorite(ctx context.Context, store interface {
	RecordFavoriteCheckFailure(context.Context, string, string, string, string) error
	ApplyFavoriteCheck(context.Context, string, string, string, string, string, []domain.FavoriteEpisode) error
}, check domain.FavoriteCheck, sources map[string]favoriteSource) error {
	now := service.timestamp()
	sourceID, workKey := check.Favorite.SourceID, check.Favorite.WorkKey
	fail := func(message string) error {
		if err := store.RecordFavoriteCheckFailure(ctx, sourceID, workKey, message, now); err != nil {
			return err
		}
		return errors.New(message)
	}
	source, exists := sources[sourceID]
	if !exists || !source.available {
		return fail(checkErrorSource)
	}
	detail, err := service.mediaForPlugin(ctx, source.plugin, source.source.ProviderKey, check.Work.WorkURL)
	if err != nil {
		return fail(checkErrorEpisodes)
	}
	if len(detail.Episodes) == 0 {
		return fail(checkErrorEmpty)
	}
	keyed := domain.AssignEpisodeKeys(detail.Episodes)
	seen := make(map[string]bool, len(keyed))
	episodes := make([]domain.FavoriteEpisode, 0, len(keyed))
	for index, episode := range keyed {
		if seen[episode.EpisodeKey] {
			continue
		}
		seen[episode.EpisodeKey] = true
		episodes = append(episodes, domain.FavoriteEpisode{
			SourceID: sourceID, WorkKey: workKey, EpisodeKey: episode.EpisodeKey,
			Title: truncateEpisodeTitle(episode.Name), Season: episode.Season, Episode: episode.Episode, Ordinal: index,
		})
	}
	latest := episodes[len(episodes)-1]
	if err = store.ApplyFavoriteCheck(ctx, sourceID, workKey, now, latest.EpisodeKey, truncateEpisodeTitle(latest.Title), episodes); err != nil {
		return fail(checkErrorEpisodes)
	}
	return nil
}
