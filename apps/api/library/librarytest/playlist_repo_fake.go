package librarytest

import (
	"altune/api/library/internal/adapters/memory"
)

type PlaylistRepo = memory.PlaylistRepo

var NewPlaylistRepo = memory.NewPlaylistRepo
