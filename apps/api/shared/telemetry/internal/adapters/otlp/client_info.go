package otlp

import (
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxPlatformLength = 32

type ClientInfo struct {
	Platform   string
	AppVersion string
}

func ClientOf(r *http.Request) ClientInfo {
	return ClientInfo{
		Platform:   cleanPlatform(r.Header.Get(PlatformHeader)),
		AppVersion: cleanVersion(r.Header.Get(AppVersionHeader)),
	}
}

func cleanPlatform(raw string) string {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" || len(value) > maxPlatformLength {
		return ""
	}
	for _, c := range value {
		isWord := c >= 'a' && c <= 'z' || c >= '0' && c <= '9'
		if !isWord && c != '-' && c != '_' {
			return ""
		}
	}
	return value
}

func cleanVersion(raw string) string {
	value := strings.TrimSpace(raw)
	if !utf8.ValidString(value) {
		return ""
	}
	value = strings.Map(func(c rune) rune {
		if unicode.IsControl(c) {
			return -1
		}
		return c
	}, value)
	return clipRunes(value, maxHeaderValue)
}

func clipRunes(value string, maxBytes int) string {
	if len(value) <= maxBytes {
		return value
	}
	end := maxBytes
	for end > 0 && !utf8.RuneStart(value[end]) {
		end--
	}
	return value[:end]
}
