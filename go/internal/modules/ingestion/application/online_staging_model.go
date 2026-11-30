package application

type stagingManifest struct {
	Version    int           `json:"version"`
	SourceID   string        `json:"sourceId"`
	WorkKey    string        `json:"workKey"`
	ChapterKey string        `json:"chapterKey"`
	ComicID    string        `json:"comicId"`
	ChapterID  string        `json:"chapterId"`
	PageCount  int           `json:"pageCount"`
	Pages      []stagingPage `json:"pages"`
}

type stagingPage struct {
	Index       int    `json:"index"`
	FileName    string `json:"fileName"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}
