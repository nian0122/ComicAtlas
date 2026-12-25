package application

import (
	"strconv"
	"time"

	"comicatlas.local/backend/internal/modules/anime/domain"
)

const (
	discoveryCacheTTL          = 60 * time.Second
	homeCacheMaxEntries        = 64
	mediaDetailCacheMaxEntries = 128
)

func homeCacheKey(sourceID, providerID string, plugin domain.Plugin, section, page int) string {
	return sourceID + "\x00" + plugin.ID + "\x00" + plugin.Version + "\x00" + plugin.PackageSHA256 +
		"\x00" + providerID + "\x00" + strconv.Itoa(section) + "\x00" + strconv.Itoa(page)
}

func mediaDetailCacheKey(sourceID, providerID, targetURL string, plugin domain.Plugin) string {
	return sourceID + "\x00" + plugin.ID + "\x00" + plugin.Version + "\x00" + plugin.PackageSHA256 +
		"\x00" + providerID + "\x00" + targetURL
}

func cloneSlice[T any](source []T) []T {
	if source == nil {
		return nil
	}
	return append([]T{}, source...)
}

func cloneIntPointer(value *int) *int {
	if value == nil {
		return nil
	}
	cloned := *value
	return &cloned
}

func cloneHomeResult(result domain.HomeResult) domain.HomeResult {
	result.Tabs = cloneSlice(result.Tabs)
	result.Items = cloneSlice(result.Items)
	return result
}

func cloneMediaDetail(detail domain.MediaDetail) domain.MediaDetail {
	detail.Tags = cloneSlice(detail.Tags)
	detail.Year = cloneIntPointer(detail.Year)
	if detail.Episodes != nil {
		episodes := make([]domain.Episode, len(detail.Episodes))
		for index, episode := range detail.Episodes {
			episode.Season = cloneIntPointer(episode.Season)
			episode.Episode = cloneIntPointer(episode.Episode)
			episodes[index] = episode
		}
		detail.Episodes = episodes
	}
	return detail
}

func cacheableMediaDetail(detail domain.MediaDetail) bool {
	return detail.Name != "" || detail.URL != "" || detail.PosterURL != "" || len(detail.Episodes) > 0
}
