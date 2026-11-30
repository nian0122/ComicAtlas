// Package imagetype 按文件头识别在线页图的真实格式，供下载与阅读缓存共用。
package imagetype

import "bytes"

var pngMagic = []byte{0x89, 'P', 'N', 'G', 0x0D, 0x0A, 0x1A, 0x0A}

var jxlContainerMagic = []byte{0x00, 0x00, 0x00, 0x0C, 'J', 'X', 'L', ' ', 0x0D, 0x0A, 0x87, 0x0A}

// Detect 只看响应头部，返回扩展名与 MIME；未知或非图片返回 ("", "", false)。
// 先按魔数判断，不信任源站 Content-Type 或 URL 扩展名。
func Detect(head []byte) (string, string, bool) {
	switch {
	case len(head) >= 3 && head[0] == 0xFF && head[1] == 0xD8 && head[2] == 0xFF:
		return ".jpg", "image/jpeg", true
	case len(head) >= len(pngMagic) && bytes.Equal(head[:len(pngMagic)], pngMagic):
		return ".png", "image/png", true
	case len(head) >= 6 && (string(head[:6]) == "GIF87a" || string(head[:6]) == "GIF89a"):
		return ".gif", "image/gif", true
	case len(head) >= 12 && string(head[:4]) == "RIFF" && string(head[8:12]) == "WEBP":
		return ".webp", "image/webp", true
	case len(head) >= 2 && head[0] == 'B' && head[1] == 'M':
		return ".bmp", "image/bmp", true
	case len(head) >= 12 && string(head[4:8]) == "ftyp":
		brands := isoBrands(head)
		if hasBrand(brands, "avif", "avis") {
			return ".avif", "image/avif", true
		}
		if hasBrand(brands, "heic", "heix", "hevc", "hevx", "mif1", "msf1") {
			return ".heic", "image/heic", true
		}
	case isJXL(head):
		return ".jxl", "image/jxl", true
	}
	return "", "", false
}

// isoBrands 返回 ISO-BMFF 的 major brand 与前几个 compatible brand。
func isoBrands(head []byte) []string {
	brands := []string{string(head[8:12])}
	for offset := 16; offset+4 <= len(head) && offset < 64; offset += 4 {
		brands = append(brands, string(head[offset:offset+4]))
	}
	return brands
}

func hasBrand(brands []string, candidates ...string) bool {
	for _, brand := range brands {
		for _, candidate := range candidates {
			if brand == candidate {
				return true
			}
		}
	}
	return false
}

func isJXL(head []byte) bool {
	if len(head) >= 2 && head[0] == 0xFF && head[1] == 0x0A {
		return true
	}
	return len(head) >= len(jxlContainerMagic) && bytes.Equal(head[:len(jxlContainerMagic)], jxlContainerMagic)
}
