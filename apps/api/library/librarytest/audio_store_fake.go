package librarytest

import (
	"altune/api/library/internal/adapters/memory"
)

type AudioStore = memory.AudioStore

var NewAudioStore = memory.NewAudioStore
