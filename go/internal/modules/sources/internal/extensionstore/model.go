package extensionstore

import "encoding/json"

type metadata struct {
	IndexV2 string `json:"index_v2"`
	Meta    struct {
		Name                  string `json:"name"`
		SigningKeyFingerprint string `json:"signingKeyFingerprint"`
	} `json:"meta"`
}

type legacyExtension struct {
	Name        string         `json:"name"`
	PackageName string         `json:"pkg"`
	APK         string         `json:"apk"`
	Language    string         `json:"lang"`
	Version     string         `json:"version"`
	VersionCode int64          `json:"code"`
	NSFW        int            `json:"nsfw"`
	Sources     []legacySource `json:"sources"`
}

type legacySource struct {
	ID       json.RawMessage `json:"id"`
	Language string          `json:"lang"`
	Name     string          `json:"name"`
	BaseURL  string          `json:"baseUrl"`
}
