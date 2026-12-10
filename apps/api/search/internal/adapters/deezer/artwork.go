package deezer

import (
	"strings"
)

func isDeezerPlaceholder(u string) bool {
	return strings.Contains(u, "/images/artist//") || strings.Contains(u, "d41d8cd98f00b204e9800998ecf8427e")
}
