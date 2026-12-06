package domain

import "errors"

var (
	ErrSignatureMismatch = errors.New("扩展签名与仓库指纹不一致")
	ErrCatalogMismatch   = errors.New("扩展包身份与目录不一致")
	// ErrCatalogInvalid 表示扩展仓库地址或索引内容无效。
	ErrCatalogInvalid = errors.New("扩展仓库内容无效")
	// ErrMihonRefNotFound 表示稳定键没有对应的扩展原始定位。
	ErrMihonRefNotFound = errors.New("扩展引用不存在")
	// ErrMihonRefConflict 表示同一稳定键已绑定不同的原始定位。
	ErrMihonRefConflict = errors.New("扩展引用冲突")
)
