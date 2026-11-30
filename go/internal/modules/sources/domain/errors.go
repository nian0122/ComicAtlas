package domain

import "errors"

var (
	// ErrPageTooLarge 表示页面图片超过配置的单页上限。
	ErrPageTooLarge = errors.New("页面图片超过上限")
	// ErrPageInvalid 表示源站返回的响应不是可识别的图片。
	ErrPageInvalid = errors.New("页面图片格式无效")
)
