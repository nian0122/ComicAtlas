package cloudstreamhost

import (
	"comicatlas.local/backend/internal/modules/anime/domain"
)

type readyInfo struct {
	Port          int `json:"port"`
	PID           int `json:"pid"`
	ProviderCount int `json:"providerCount"`
}

type protocolEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type healthResponse struct {
	Status    string            `json:"status"`
	Protocol  int               `json:"protocol"`
	Runtime   string            `json:"runtime"`
	PluginID  string            `json:"pluginId"`
	Version   string            `json:"version"`
	Providers []domain.Provider `json:"providers"`
}

type providersResponse struct {
	Providers []domain.Provider `json:"providers"`
}

type homeRequest struct {
	ProviderID string `json:"providerId"`
	Section    int    `json:"section"`
	Page       int    `json:"page"`
}

type searchRequest struct {
	ProviderID string `json:"providerId"`
	Query      string `json:"query"`
	Page       int    `json:"page"`
}

type mediaRequest struct {
	ProviderID string `json:"providerId"`
	URL        string `json:"url"`
}

type streamsRequest struct {
	ProviderID string `json:"providerId"`
	Data       string `json:"data"`
	IsMovie    bool   `json:"isMovie"`
}

type homeResponse struct {
	Tabs    []domain.HomeTab      `json:"tabs"`
	Items   []domain.MediaSummary `json:"items"`
	HasNext bool                  `json:"hasNext"`
}

type searchResponse struct {
	Items   []domain.MediaSummary `json:"items"`
	HasNext bool                  `json:"hasNext"`
}

type hostMedia struct {
	Name      string           `json:"name"`
	URL       string           `json:"url"`
	PosterURL string           `json:"posterUrl"`
	Plot      string           `json:"plot"`
	Year      *int             `json:"year"`
	Tags      []string         `json:"tags"`
	Type      string           `json:"type"`
	Episodes  []domain.Episode `json:"episodes"`
}

type streamsResponse struct {
	Links    []domain.StreamLink `json:"links"`
	TimedOut bool                `json:"timedOut"`
}
