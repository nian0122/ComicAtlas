package imageproxy

import (
	"bytes"
	"encoding/binary"
	"mime"
	"strings"
)

// allowedDeclaredImageType 校验上游声明的 Content-Type；仅允许安全位图/通用二进制，拒绝 HTML/SVG/脚本等。
func allowedDeclaredImageType(value string) bool {
	if strings.TrimSpace(value) == "" {
		return true
	}
	mediaType, _, err := mime.ParseMediaType(value)
	if err != nil {
		return false
	}
	switch strings.ToLower(mediaType) {
	case "image/jpeg", "image/jpg", "image/pjpeg", "image/png", "image/gif", "image/webp",
		"image/bmp", "image/x-ms-bmp",
		"application/octet-stream", "binary/octet-stream":
		return true
	default:
		return false
	}
}

// sniffImage 只根据真实字节识别可安全展示的位图格式，返回规范化安全 Content-Type；未知格式返回空。
func sniffImage(data []byte) string {
	switch {
	case len(data) >= 3 && data[0] == 0xff && data[1] == 0xd8 && data[2] == 0xff:
		return "image/jpeg"
	case len(data) >= 8 && bytes.Equal(data[:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}):
		return "image/png"
	case len(data) >= 6 && (string(data[:6]) == "GIF87a" || string(data[:6]) == "GIF89a"):
		return "image/gif"
	case len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WEBP":
		return "image/webp"
	case isBMP(data):
		return "image/bmp"
	default:
		return ""
	}
}

func isBMP(data []byte) bool {
	if len(data) < 18 || data[0] != 'B' || data[1] != 'M' {
		return false
	}
	// BMP 保留字段必须为 0，且像素偏移与 DIB 头大小需合理，避免仅以 "BM" 开头的文本被误判。
	if data[6] != 0 || data[7] != 0 || data[8] != 0 || data[9] != 0 {
		return false
	}
	offset := int(binary.LittleEndian.Uint32(data[10:14]))
	dibSize := int(binary.LittleEndian.Uint32(data[14:18]))
	if offset < 14 || offset > len(data) {
		return false
	}
	switch dibSize {
	case 12, 40, 52, 56, 108, 124:
		return true
	default:
		return false
	}
}
