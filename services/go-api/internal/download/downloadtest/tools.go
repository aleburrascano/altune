package downloadtest

import (
	"altune/go-api/internal/download/internal/adapters/memory"
	"altune/go-api/internal/download/internal/adapters/ytdlp"
	"altune/go-api/internal/download/internal/domain"
)

type TrackID = domain.TrackID

func FfprobeAvailable(ffmpegLocation string) (ffprobe, ffmpeg bool) {
	return ytdlp.MustNewFfprobeProber(ffmpegLocation, memory.NoopVerifySkipRecorder(), ytdlp.ProberSettings{}).Available()
}
