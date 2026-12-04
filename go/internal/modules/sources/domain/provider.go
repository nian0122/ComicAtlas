package domain

import (
	"strconv"
	"strings"
)

const EHentaiID = "ehentai"

func IsExtensionID(id string) bool { return strings.HasPrefix(id, "mihon-") }
func IsBuiltinID(id string) bool   { return id == EHentaiID }
func IsRuleID(id string) bool      { return !IsBuiltinID(id) && !IsExtensionID(id) }

// ExtensionSourceID 把扩展包装载的十进制来源 ID 转成注册表来源 ID。
func ExtensionSourceID(id int64) string { return "mihon-" + strconv.FormatInt(id, 10) }
