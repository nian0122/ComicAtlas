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

// singleIndex 是仓库根目录单文件 index.json 的结构，元数据、签名指纹与扩展清单合并在同一个文件中。
type singleIndex struct {
	Name          string `json:"name"`
	SigningKey    string `json:"signingKey"`
	ExtensionList *struct {
		Extensions *[]singleExtension `json:"extensions"`
	} `json:"extensionList"`
}

type singleExtension struct {
	Name        string `json:"name"`
	PackageName string `json:"packageName"`
	Resources   struct {
		APKURL  string `json:"apkUrl"`
		IconURL string `json:"iconUrl"`
	} `json:"resources"`
	ExtensionLib   string         `json:"extensionLib"`
	VersionCode    string         `json:"versionCode"`
	VersionName    string         `json:"versionName"`
	ContentWarning string         `json:"contentWarning"`
	Sources        []singleSource `json:"sources"`
}

type singleSource struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Language string `json:"language"`
	HomeURL  string `json:"homeUrl"`
}
