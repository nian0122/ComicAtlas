package cloudstreamrepo

import "encoding/json"

type manifest struct {
	ManifestVersion json.RawMessage `json:"manifestVersion"`
	PluginLists     json.RawMessage `json:"pluginLists"`
	Name            string          `json:"name"`
	IconURL         string          `json:"iconUrl"`
}

type rawPlugin struct {
	Name         string          `json:"name"`
	InternalName string          `json:"internalName"`
	URL          string          `json:"url"`
	Version      json.RawMessage `json:"version"`
	Description  string          `json:"description"`
	Language     string          `json:"language"`
	TVTypes      json.RawMessage `json:"tvTypes"`
	Types        json.RawMessage `json:"types"`
	IconURL      string          `json:"iconUrl"`
	FileHash     string          `json:"fileHash"`
	Status       json.RawMessage `json:"status"`
}
