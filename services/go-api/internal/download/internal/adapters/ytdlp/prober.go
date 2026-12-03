package ytdlp

import (
	"altune/go-api/internal/download/internal/domain"
	"altune/go-api/internal/download/internal/ports"
	"altune/go-api/internal/shared/childprocess"
	"altune/go-api/internal/shared/logging"
	"altune/go-api/internal/shared/music"
	"altune/go-api/internal/shared/redact"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	probeTimeout = 30 * time.Second

	defaultDecodeTimeout = 90 * time.Second
)

type FfprobeProber struct {
	ffprobe       string
	ffmpeg        string
	decodeTimeout time.Duration
	skips         ports.VerifySkipRecorder
}

func WithDecodeTimeout(timeout time.Duration) func(*FfprobeProber) {
	return func(p *FfprobeProber) {
		if timeout > 0 {
			p.decodeTimeout = timeout
		}
	}
}

var ErrSkipRecorderRequired = errors.New("ytdlp: a verify-skip recorder is required")

func NewFfprobeProber(ffmpegLocation string, skips ports.VerifySkipRecorder, opts ...func(*FfprobeProber)) (*FfprobeProber, error) {
	if skips == nil {
		return nil, ErrSkipRecorderRequired
	}
	p := &FfprobeProber{
		ffprobe:       childprocess.ResolveBinary("ffprobe", ffmpegLocation),
		ffmpeg:        childprocess.ResolveBinary("ffmpeg", ffmpegLocation),
		decodeTimeout: defaultDecodeTimeout,
		skips:         skips,
	}
	for _, opt := range opts {
		opt(p)
	}
	return p, nil
}

func MustNewFfprobeProber(ffmpegLocation string, skips ports.VerifySkipRecorder, opts ...func(*FfprobeProber)) *FfprobeProber {
	p, err := NewFfprobeProber(ffmpegLocation, skips, opts...)
	if err != nil {
		panic(err)
	}
	return p
}

func (p *FfprobeProber) recordSkip(gate string) {
	p.skips.RecordVerifySkip(gate)
}

func (p *FfprobeProber) Available() (ffprobe, ffmpeg bool) {
	return childprocess.BinaryRunnable(p.ffprobe), childprocess.BinaryRunnable(p.ffmpeg)
}

func (p *FfprobeProber) ProbeDuration(ctx context.Context, filePath string) (music.TrackLength, error) {
	output, _, err := childprocess.RunWithTimeout(ctx, probeTimeout, p.ffprobe,
		"-v", "quiet",
		"-print_format", "json",
		"-show_format",
		filePath,
	)
	if err != nil {
		return music.TrackLength{}, fmt.Errorf("ffprobe: %w", err)
	}

	var probe struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal([]byte(output), &probe); err != nil {
		return music.TrackLength{}, fmt.Errorf("parse ffprobe output: %w", err)
	}

	seconds, err := strconv.ParseFloat(probe.Format.Duration, 64)
	if err != nil {
		return music.TrackLength{}, fmt.Errorf("parse duration %q: %w", probe.Format.Duration, err)
	}
	if seconds <= 0 {
		return music.TrackLength{}, fmt.Errorf("invalid duration: %.2f", seconds)
	}
	duration, err := music.TrackLengthOf(seconds)
	if err != nil {
		return music.TrackLength{}, fmt.Errorf("invalid duration %.2f: %w", seconds, err)
	}
	return duration, nil
}

func (p *FfprobeProber) ValidateDecodable(ctx context.Context, filePath string) error {
	decodeCtx, cancel := context.WithTimeout(ctx, p.decodeTimeout)
	defer cancel()

	_, stderr, err := childprocess.Run(decodeCtx, p.ffmpeg,
		"-v", "error",
		"-i", filePath,
		"-f", "null",
		"-",
	)
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return fmt.Errorf("decode check stopped: %w", ctx.Err())
	case errors.Is(decodeCtx.Err(), context.DeadlineExceeded):
		slog.WarnContext(ctx, "acquisition.decode_timeout_accepting",
			"file", filePath, "timeout", p.decodeTimeout.String())
		p.recordSkip(domain.SkipDecodeTimeout)
		return nil
	case errors.As(err, &exitErr):
		return fmt.Errorf("audio stream failed to decode: %s", firstLine(stderr))
	default:
		slog.WarnContext(ctx, "acquisition.decoder_unavailable_accepting",
			"file", filePath, logging.KeyError, redact.LogError(err))
		p.recordSkip(domain.SkipDecoderUnavailable)
		return nil
	}
}

const maxDiagnosticBytes = 200

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > maxDiagnosticBytes {
		cut := maxDiagnosticBytes
		for cut > 0 && !utf8.RuneStart(s[cut]) {
			cut--
		}
		s = s[:cut]
	}
	if s == "" {
		return "decoder produced no diagnostic output"
	}
	return s
}
