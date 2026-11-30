package domain

import "strings"

const KomiicID = "komiic"
const EHentaiID = "ehentai"

func IsExtensionID(id string) bool { return strings.HasPrefix(id, "mihon-") }
func IsBuiltinID(id string) bool   { return id == KomiicID || id == EHentaiID }
func IsRuleID(id string) bool      { return !IsBuiltinID(id) && !IsExtensionID(id) }
