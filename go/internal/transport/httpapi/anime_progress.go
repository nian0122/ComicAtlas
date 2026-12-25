package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	animedomain "comicatlas.local/backend/internal/modules/anime/domain"
)

type animeOptionalString struct {
	Set   bool
	Value string
}

func (value *animeOptionalString) UnmarshalJSON(data []byte) error {
	if strings.TrimSpace(string(data)) == "null" {
		return errors.New("字段不能为 null")
	}
	var parsed string
	if err := json.Unmarshal(data, &parsed); err != nil {
		return err
	}
	value.Set, value.Value = true, parsed
	return nil
}

type animeOptionalInt64 struct {
	Set   bool
	Value int64
}

func (value *animeOptionalInt64) UnmarshalJSON(data []byte) error {
	if strings.TrimSpace(string(data)) == "null" {
		return errors.New("字段不能为 null")
	}
	text := strings.TrimSpace(string(data))
	if text == "" || text[0] == '"' || text[0] == 't' || text[0] == 'f' {
		return errors.New("需要整数")
	}
	if strings.ContainsAny(text, ".eE") {
		return errors.New("需要整数")
	}
	parsed, err := strconv.ParseInt(text, 10, 64)
	if err != nil {
		return err
	}
	value.Set, value.Value = true, parsed
	return nil
}

type AnimeProgressSaveRequest struct {
	SourceID       string              `json:"sourceId"`
	URL            string              `json:"url"`
	EpisodeKey     string              `json:"episodeKey"`
	EpisodeTitle   animeOptionalString `json:"episodeTitle"`
	EpisodeOrdinal animeOptionalInt    `json:"episodeOrdinal"`
	PositionMs     animeOptionalInt64  `json:"positionMs"`
	DurationMs     animeOptionalInt64  `json:"durationMs"`
	Ended          animeOptionalBool   `json:"ended"`
}

type AnimeProgressList struct {
	Items []animedomain.ProgressItem `json:"items"`
}

// serveAnimeProgress 处理观看进度的 POST 查询与 PUT 保存，作品 URL 只走请求体。
func (application *Application) serveAnimeProgress(response http.ResponseWriter, request *http.Request, resource []string) (int, bool) {
	if len(resource) < 2 || resource[1] != "progress" {
		return 0, false
	}
	if request.URL.RawQuery != "" {
		return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "动漫进度不接受查询参数"), true
	}
	switch {
	case len(resource) == 3 && resource[2] == "query":
		if !onlineMethod(response, request, http.MethodPost) {
			return http.StatusMethodNotAllowed, true
		}
		var body AnimeMediaDetailRequest
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest, true
		}
		sourceID := strings.TrimSpace(body.SourceID)
		if sourceID == "" || len(sourceID) > 200 || !validAnimePathID(sourceID) ||
			strings.TrimSpace(body.URL) == "" || strings.TrimSpace(body.URL) != body.URL || len(body.URL) > 8192 {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "动漫进度参数无效"), true
		}
		items, err := application.Anime.QueryProgress(request.Context(), sourceID, body.URL)
		if err != nil {
			return animeError(response, err), true
		}
		if items == nil {
			items = []animedomain.ProgressItem{}
		}
		writeData(response, AnimeProgressList{Items: items})
		return http.StatusOK, true
	case len(resource) == 2:
		if !onlineMethod(response, request, http.MethodPut) {
			return http.StatusMethodNotAllowed, true
		}
		var body AnimeProgressSaveRequest
		if !decodeBody(response, request, &body) {
			return http.StatusBadRequest, true
		}
		if !body.PositionMs.Set || !body.DurationMs.Set {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "观看进度数值无效"), true
		}
		sourceID := strings.TrimSpace(body.SourceID)
		if sourceID == "" || len(sourceID) > 200 || !validAnimePathID(sourceID) ||
			strings.TrimSpace(body.URL) == "" || strings.TrimSpace(body.URL) != body.URL || len(body.URL) > 8192 {
			return fail(response, http.StatusBadRequest, "VALIDATION_ERROR", "动漫进度参数无效"), true
		}
		input := animedomain.ProgressInput{
			SourceID: sourceID, URL: body.URL, EpisodeKey: body.EpisodeKey,
			PositionMs: body.PositionMs.Value, DurationMs: body.DurationMs.Value,
		}
		if body.EpisodeTitle.Set {
			input.EpisodeTitle = body.EpisodeTitle.Value
		}
		if body.EpisodeOrdinal.Set {
			value := body.EpisodeOrdinal.Value
			input.EpisodeOrdinal = &value
		}
		if body.Ended.Set {
			input.Ended = body.Ended.Value
		}
		item, err := application.Anime.SaveProgress(request.Context(), input)
		if err != nil {
			return animeError(response, err), true
		}
		writeData(response, item)
		return http.StatusOK, true
	default:
		return fail(response, http.StatusNotFound, "NOT_FOUND", "资源不存在"), true
	}
}
