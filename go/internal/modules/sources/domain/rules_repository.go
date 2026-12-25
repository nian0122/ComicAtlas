package domain

import (
	"crypto/sha256"
	"encoding/hex"
)

// RepositoryID 返回规范化仓库地址的稳定短标识。
func RepositoryID(url string) string {
	sum := sha256.Sum256([]byte(url))
	return hex.EncodeToString(sum[:8])
}
