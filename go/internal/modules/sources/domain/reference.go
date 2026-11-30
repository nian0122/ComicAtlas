package domain

// WorkRef 唯一定位一个书源中的作品；WorkKey 由书源实现从稳定上游标识取得，
// 不包含标题、排序位置或临时地址。
type WorkRef struct {
	SourceID string
	WorkKey  string
}

// ChapterRef 在作品引用上追加书源内的章节键。
type ChapterRef struct {
	SourceID   string
	WorkKey    string
	ChapterKey string
}
