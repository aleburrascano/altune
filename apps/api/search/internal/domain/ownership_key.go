package domain

import (
	"altune/api/shared/music"
)

const isrcKeyPrefix = "isrc:"

func OwnershipISRCKey(isrc string) string {
	canonical := music.CanonicalISRC(isrc)
	if canonical == "" {
		return ""
	}
	return isrcKeyPrefix + canonical
}
