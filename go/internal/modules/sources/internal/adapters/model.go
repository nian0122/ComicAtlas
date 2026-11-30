package adapters

// Komiic GraphQL 响应的数据模型。
type komiicComic struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	ImageURL    string `json:"imageUrl"`
	Description string `json:"description"`
	Status      string `json:"status"`
}

type komiicChapter struct {
	ID     string `json:"id"`
	Serial string `json:"serial"`
}

type komiicImage struct {
	ID          string `json:"id"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	Kid         string `json:"kid"`
	OrderNumber int    `json:"orderNumber"`
}

type komiicTicket struct {
	URL    string `json:"url"`
	Ticket string `json:"ticket"`
	Kid    string `json:"kid"`
}

type komiicCategory struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Group      string `json:"group"`
	ComicCount int    `json:"comicCount"`
}
