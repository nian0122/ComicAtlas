package playbackproxy

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
)

var srtTimestamp = regexp.MustCompile(`(\d+):(\d{2}):(\d{2})[,.](\d{1,3})`)

// SRTToVTT 将 SRT 字幕转换为 WebVTT：去掉序号、统一换行与时间戳小数分隔符，并保留 cue 设置。
func SRTToVTT(data []byte) ([]byte, error) {
	content := strings.TrimPrefix(string(data), "\uFEFF")
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.ReplaceAll(content, "\r", "\n")
	if strings.TrimSpace(content) == "" {
		return nil, errors.New("SRT 字幕为空")
	}
	blocks := splitSRTBlocks(content)
	cues := make([]string, 0, len(blocks))
	for _, lines := range blocks {
		if isDecimalDigits(strings.TrimSpace(lines[0])) {
			lines = lines[1:]
		}
		if len(lines) == 0 || !strings.Contains(lines[0], "-->") {
			return nil, errors.New("SRT 字幕缺少时间轴")
		}
		timing, ok := normalizeSRTTiming(strings.TrimSpace(lines[0]))
		if !ok {
			return nil, errors.New("SRT 字幕时间轴无效")
		}
		cueLines := append([]string{timing}, lines[1:]...)
		cues = append(cues, strings.Join(cueLines, "\n"))
	}
	if len(cues) == 0 {
		return nil, errors.New("SRT 字幕没有可用字幕项")
	}
	var output bytes.Buffer
	output.WriteString("WEBVTT\n\n")
	output.WriteString(strings.Join(cues, "\n\n"))
	output.WriteString("\n")
	return output.Bytes(), nil
}

// splitSRTBlocks 以空行或仅含空格/制表符的行分隔 cue，块内保留字幕文本原样。
func splitSRTBlocks(content string) [][]string {
	var blocks [][]string
	var current []string
	for _, line := range strings.Split(content, "\n") {
		if strings.TrimSpace(line) == "" {
			if len(current) > 0 {
				blocks = append(blocks, current)
				current = nil
			}
			continue
		}
		current = append(current, line)
	}
	if len(current) > 0 {
		blocks = append(blocks, current)
	}
	return blocks
}

// normalizeSRTTiming 将时间戳转为严格 WebVTT 形式：小时至少两位，毫秒统一三位。
func normalizeSRTTiming(timing string) (string, bool) {
	matched := false
	normalized := srtTimestamp.ReplaceAllStringFunc(timing, func(value string) string {
		matched = true
		parts := srtTimestamp.FindStringSubmatch(value)
		hours := parts[1]
		if len(hours) < 2 {
			hours = strings.Repeat("0", 2-len(hours)) + hours
		}
		millis := parts[4]
		if len(millis) < 3 {
			millis += strings.Repeat("0", 3-len(millis))
		}
		return hours + ":" + parts[2] + ":" + parts[3] + "." + millis
	})
	return normalized, matched && strings.Contains(normalized, "-->")
}

func isDecimalDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, current := range value {
		if current < '0' || current > '9' {
			return false
		}
	}
	return true
}

func isWebVTT(data []byte) bool {
	content := strings.TrimPrefix(string(data), "\uFEFF")
	content = strings.TrimLeft(content, " \t\r\n")
	return strings.HasPrefix(content, "WEBVTT")
}
