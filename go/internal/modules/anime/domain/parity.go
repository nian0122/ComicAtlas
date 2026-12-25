package domain

import (
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// MaxSourceGroupRunes 是来源自定义分组的最大字符数。
	MaxSourceGroupRunes = 40
	// MinSortOrder 与 MaxSortOrder 是来源排序值的合法边界。
	MinSortOrder = -1000000
	MaxSortOrder = 1000000
	// MaxSourceIDs 是一次批量分组允许的最大来源数。
	MaxSourceIDs = 200
	// MaxProgressMs 是进度位置与时长的上限（7 天）。
	MaxProgressMs int64 = 7 * 24 * 60 * 60 * 1000
	// MaxEpisodeTitleRunes 是进度或收藏剧集标题的最大字符数。
	MaxEpisodeTitleRunes = 500
	// MaxEpisodeOrdinal 是详情剧集顺序字段的上限。
	MaxEpisodeOrdinal = 1000000
)

// DefaultSourceSettings 返回没有设置记录时使用的默认值。
func DefaultSourceSettings() SourceSettings {
	return SourceSettings{Enabled: true}
}

// Empty 表示 PATCH 没有提供任何可修改字段。
func (patch SourceSettingsPatch) Empty() bool {
	return patch.Enabled == nil && patch.Hidden == nil && patch.SortOrder == nil
}

func sha256Hex(text string) string {
	digest := sha256.Sum256([]byte(text))
	return hex.EncodeToString(digest[:])
}

// WorkKey 由来源 ID 与完整原始作品 URL 派生稳定作品键。
func WorkKey(sourceID, rawURL string) string {
	return sha256Hex(sourceID + "\u0000" + rawURL)
}

// ValidOpaqueKey 校验 64 位小写十六进制不透明键（作品键或剧集键）。
func ValidOpaqueKey(key string) bool {
	if len(key) != 64 {
		return false
	}
	for _, current := range key {
		if (current < 'a' || current > 'f') && (current < '0' || current > '9') {
			return false
		}
	}
	return true
}

// AssignEpisodeKeys 按规格由剧集元数据派生每集稳定键，不修改入参。
func AssignEpisodeKeys(episodes []Episode) []Episode {
	result := make([]Episode, len(episodes))
	bases := make([]string, len(episodes))
	counts := make(map[string]int, len(episodes))
	for index, episode := range episodes {
		result[index] = episode
		var base string
		switch {
		case episode.Episode != nil:
			season := 0
			if episode.Season != nil {
				season = *episode.Season
			}
			base = "s" + strconv.Itoa(season) + "e" + strconv.Itoa(*episode.Episode)
		case strings.TrimSpace(episode.Name) != "":
			base = strings.TrimSpace(episode.Name)
		default:
			base = sha256Hex(episode.Data)
		}
		bases[index] = base
		counts[base]++
	}
	occurrences := make(map[string]int, len(episodes))
	for index := range result {
		base := bases[index]
		finalBase := base
		if counts[base] > 1 {
			occurrence := occurrences[base]
			occurrences[base] = occurrence + 1
			finalBase = base + "\u0000" + strconv.Itoa(occurrence)
		}
		result[index].EpisodeKey = sha256Hex("episode\u0000" + finalBase)
	}
	return result
}

// NormalizeProgress 校验并归一化单集观看进度。
func NormalizeProgress(input ProgressInput) (ProgressItem, error) {
	if !ValidOpaqueKey(input.EpisodeKey) {
		return ProgressItem{}, NewError(ErrValidation, "剧集键无效", nil)
	}
	if input.PositionMs < 0 || input.DurationMs < 0 || input.PositionMs > MaxProgressMs || input.DurationMs > MaxProgressMs {
		return ProgressItem{}, NewError(ErrValidation, "观看进度数值无效", nil)
	}
	if utf8.RuneCountInString(input.EpisodeTitle) > MaxEpisodeTitleRunes {
		return ProgressItem{}, NewError(ErrValidation, "剧集名称过长", nil)
	}
	ordinal := 0
	if input.EpisodeOrdinal != nil {
		ordinal = *input.EpisodeOrdinal
		if ordinal < 0 || ordinal > MaxEpisodeOrdinal {
			return ProgressItem{}, NewError(ErrValidation, "剧集顺序无效", nil)
		}
	}
	position := input.PositionMs
	duration := input.DurationMs
	if duration > 0 && position > duration {
		position = duration
	}
	completed := input.Ended
	if !completed && duration > 0 {
		threshold := (duration*95 + 99) / 100
		completed = position >= threshold
	}
	return ProgressItem{
		EpisodeKey: input.EpisodeKey, EpisodeTitle: input.EpisodeTitle, EpisodeOrdinal: ordinal,
		PositionMs: position, DurationMs: duration, Completed: completed,
	}, nil
}

// NormalizeSourceGroup 去除分组首尾空白并校验最大长度。
func NormalizeSourceGroup(raw string) (string, error) {
	group := strings.TrimSpace(raw)
	if utf8.RuneCountInString(group) > MaxSourceGroupRunes {
		return "", NewError(ErrValidation, "来源分组过长", nil)
	}
	return group, nil
}

// ValidateSortOrder 校验来源排序值边界。
func ValidateSortOrder(value int) error {
	if value < MinSortOrder || value > MaxSortOrder {
		return NewError(ErrValidation, "来源排序值无效", nil)
	}
	return nil
}

// ValidateSourceIDs 校验批量分组的来源 ID 数量、唯一性与基本格式。
func ValidateSourceIDs(ids []string) error {
	if len(ids) < 1 || len(ids) > MaxSourceIDs {
		return NewError(ErrValidation, "来源列表数量无效", nil)
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		if strings.TrimSpace(id) == "" || len(id) > 200 || seen[id] {
			return NewError(ErrValidation, "来源列表包含重复或无效项", nil)
		}
		seen[id] = true
	}
	return nil
}

// ApplySourceSettings 把 PATCH 字段应用到当前设置并校验边界。
func ApplySourceSettings(current SourceSettings, patch SourceSettingsPatch) (SourceSettings, error) {
	if patch.Empty() {
		return SourceSettings{}, NewError(ErrValidation, "至少提供一个来源设置字段", nil)
	}
	if patch.Enabled != nil {
		current.Enabled = *patch.Enabled
	}
	if patch.Hidden != nil {
		current.Hidden = *patch.Hidden
	}
	if patch.SortOrder != nil {
		if err := ValidateSortOrder(*patch.SortOrder); err != nil {
			return SourceSettings{}, err
		}
		current.SortOrder = *patch.SortOrder
	}
	return current, nil
}
