package domain

import (
	"encoding/hex"
	"strings"
)

// VerifyPackageHash 校验目录声明的 sha256-<hex> 摘要；其他格式或空声明不在此校验。
func VerifyPackageHash(declared, actual string) error {
	if !strings.HasPrefix(declared, "sha256-") {
		return nil
	}
	expected := strings.TrimPrefix(declared, "sha256-")
	if len(expected) != 64 {
		return NewError(ErrPackageHash, "", nil)
	}
	if _, err := hex.DecodeString(expected); err != nil {
		return NewError(ErrPackageHash, "", err)
	}
	if !strings.EqualFold(expected, actual) {
		return NewError(ErrPackageHash, "", nil)
	}
	return nil
}
