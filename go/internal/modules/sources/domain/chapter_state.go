package domain

// ValidChapterStateRef 校验在线章节状态引用；作品与章节键沿用在线来源的键规则。
func ValidChapterStateRef(ref ChapterRef) bool {
	return ValidFavoriteKey(ref.SourceID, ref.WorkKey) && validFavoriteKey(ref.ChapterKey)
}
