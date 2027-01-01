package history

import (
	"regexp"
	"strings"
)

var whitespaceRe = regexp.MustCompile(`\s+`)

var noisePatterns = []string{
	"official music video", "official video", "music video",
	"lyric video", "lyrics", "audio",
	"hq", "hd", "4k", "1080p", "720p",
	"full album", "visualizer", "visualiser", "topic",
}

var noiseRes = compileNoisePatterns(noisePatterns)

func compileNoisePatterns(patterns []string) []*regexp.Regexp {
	res := make([]*regexp.Regexp, len(patterns))
	for i, p := range patterns {
		res[i] = regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(p) + `\b`)
	}
	return res
}

var pastedVideoTitleRe = regexp.MustCompile(`^(.*\s[-–—]\s.*?)\s*[(\[]([^)\]]*)[)\]]$`)

func stripNoise(text string) string {
	for _, re := range noiseRes {
		text = re.ReplaceAllString(text, " ")
	}
	return strings.TrimSpace(whitespaceRe.ReplaceAllString(text, " "))
}

func SearchText(raw string) string {
	trimmed := strings.TrimSpace(raw)
	match := pastedVideoTitleRe.FindStringSubmatch(trimmed)
	if len(match) == 0 || stripNoise(match[2]) != "" {
		return trimmed
	}
	return strings.TrimSpace(strings.TrimRight(match[1], " -–—"))
}
