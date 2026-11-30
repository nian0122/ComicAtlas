package keiyoushi

type metadata struct {
	IndexV2 string `json:"index_v2"`
	Meta    struct {
		SigningKeyFingerprint string `json:"signingKeyFingerprint"`
	} `json:"meta"`
}
