package youtube

import "slices"

const musicCategory = "Music"

func IsMusic(categories []string) bool { return slices.Contains(categories, musicCategory) }
