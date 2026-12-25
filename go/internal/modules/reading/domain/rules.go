package domain

func ValidPage(page, size int) bool { return page >= 1 && page <= 1000000 && size >= 1 && size <= 100 }

func ValidTarget(kind string) bool { return kind == "comic" || kind == "chapter" || kind == "media" }

func ValidHistoryKind(kind string) bool {
	return kind == "" || kind == "local" || kind == "online" || kind == "anime"
}
