package downloadtest

import (
	"altune/api/download/internal/adapters/memory"
	"altune/api/download/internal/adapters/ytdlp"
)

func FfprobeAvailable(ffmpegLocation string) (ffprobe, ffmpeg bool) {
	return ytdlp.MustNewFfprobeProber(ffmpegLocation, memory.NoopVerifySkipRecorder(), ytdlp.ProberSettings{}).Available()
}
