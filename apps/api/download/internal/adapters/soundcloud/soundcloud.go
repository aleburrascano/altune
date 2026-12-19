package soundcloud

import (
	"altune/api/download/internal/core"
	"strings"
)

const Provider core.RecordingProvider = "soundcloud"

const host = "soundcloud.com"

func IsHost(name string) bool {
	name = strings.ToLower(name)
	return name == host || strings.HasSuffix(name, "."+host)
}
