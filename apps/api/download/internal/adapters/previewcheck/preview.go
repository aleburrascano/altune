package previewcheck

import (
	"altune/api/download/internal/core"
	"altune/api/platform/outbound"
	"altune/api/shared/childprocess"
	"altune/api/shared/clock"
	"altune/api/shared/music"
	"altune/api/shared/resilience"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

const (
	BaseURL           = "https://api.deezer.com"
	deezerUserAgent   = "altune-deezerpreview/1.0"
	deezerQuotaCode   = 4
	deezerNoDataCode  = 800
	deezerAttempts    = 5
	deezerBackoff     = 10 * time.Second
	deezerTrackCap    = 1 << 20
	previewAudioCap   = 4 << 20
	rawPrintTimeout   = 90 * time.Second
	rawPrintSeconds   = 1200
	previewFilePrefix = core.TempDirPrefix + "preview-"
)

var deezerPause = resilience.MustCappedBackoff(deezerBackoff, deezerBackoff<<(deezerAttempts-1), resilience.BackoffSettings{})

var ErrDeezerThrottled = errors.New("deezer is still throttling after retries")

const Provider core.RecordingProvider = "deezer"

type TrackID string

const (
	noLookupKey       = "no ISRC or Deezer track id to look a preview up by"
	unknownToDeezer   = "deezer does not know this track"
	noPreviewAtDeezer = "deezer has no preview for this track"
)

const FingerprintedItemCap = 9500

type Clip struct {
	DeezerTrackID TrackID
	DeezerTitle   string
	Print         []uint32
	Unavailable   string
}

type Target struct {
	ISRC          string
	DeezerTrackID TrackID
}

func targetOf(track core.PreviewTarget) Target {
	target := Target{ISRC: track.ISRC}
	for _, source := range track.Sources {
		if source.Provider == string(Provider) {
			target.DeezerTrackID = TrackID(source.ExternalID)
		}
	}
	return target
}

type RawFingerprint interface {
	Print(ctx context.Context, audioPath string) ([]uint32, error)
}

type FpcalcPrinter struct{ binary string }

func NewFpcalcPrinter(binary string) FpcalcPrinter { return FpcalcPrinter{binary: binary} }

type rawPrintBody struct {
	Fingerprint []uint32 `json:"fingerprint"`
}

func (f FpcalcPrinter) Print(ctx context.Context, audioPath string) ([]uint32, error) {
	stdout, stderr, err := childprocess.RunWithTimeout(ctx, rawPrintTimeout, f.binary, "-raw", "-json", "-length", strconv.Itoa(rawPrintSeconds), audioPath)
	if err != nil {
		return nil, fmt.Errorf("fpcalc -raw: %w (stderr: %s)", err, stderr)
	}
	var body rawPrintBody
	if err := json.Unmarshal([]byte(stdout), &body); err != nil {
		return nil, fmt.Errorf("parse fpcalc -raw output: %w", err)
	}
	if len(body.Fingerprint) == 0 {
		return nil, ErrEmptyPrint
	}
	return body.Fingerprint, nil
}

type cooldown struct {
	mu    sync.Mutex
	until time.Time
	now   clock.Func
}

func (c *cooldown) extendTo(deadline time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if deadline.After(c.until) {
		c.until = deadline
	}
}

func (c *cooldown) remaining() time.Duration {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.until.Sub(c.now())
}

type Previews struct {
	client  *http.Client
	baseURL string
	backoff resilience.BackoffPolicy
	pause   cooldown
	printer RawFingerprint
	sleep   clock.Sleeper
	now     clock.Func
}

var (
	ErrSleeperRequired = errors.New("previewcheck: the Deezer client needs a sleeper")
	ErrClockRequired   = errors.New("previewcheck: the Deezer client needs a clock")
)

type Deps struct {
	Client  *http.Client
	BaseURL string
	Printer RawFingerprint
	Sleep   clock.Sleeper
	Now     clock.Func
}

func New(d Deps) (*Previews, error) {
	if d.Sleep == nil {
		return nil, fmt.Errorf("previewcheck.New: %w", ErrSleeperRequired)
	}
	if d.Now == nil {
		return nil, fmt.Errorf("previewcheck.New: %w", ErrClockRequired)
	}
	return &Previews{client: d.Client, baseURL: d.BaseURL, backoff: deezerPause, printer: d.Printer, sleep: d.Sleep, now: d.Now, pause: cooldown{now: d.Now}}, nil
}

func MustNew(d Deps) *Previews {
	previews, err := New(d)
	if err != nil {
		panic(err)
	}
	return previews
}

type deezerTrackBody struct {
	Error *struct {
		Code int `json:"code"`
	} `json:"error"`
	ID      int64  `json:"id"`
	Title   string `json:"title"`
	Preview string `json:"preview"`
}

func trackPath(identity Target) string {
	switch {
	case identity.ISRC != "":
		return "/track/isrc:" + url.PathEscape(music.CanonicalISRC(identity.ISRC))
	case identity.DeezerTrackID != "":
		return "/track/" + url.PathEscape(string(identity.DeezerTrackID))
	}
	return ""
}

func (d *Previews) Clip(ctx context.Context, identity Target) (Clip, error) {
	path := trackPath(identity)
	if path == "" {
		return Clip{Unavailable: noLookupKey}, nil
	}
	track, err := d.track(ctx, path)
	if err != nil {
		return Clip{}, err
	}
	if reason := track.unavailability(); reason != "" {
		return Clip{Unavailable: reason}, nil
	}
	prints, err := d.fingerprintPreview(ctx, track.Preview)
	if err != nil {
		return Clip{}, err
	}
	return Clip{DeezerTrackID: TrackID(strconv.FormatInt(track.ID, 10)), DeezerTitle: track.Title, Print: prints}, nil
}

func (b deezerTrackBody) unavailability() string {
	switch {
	case b.Error != nil:
		return unknownToDeezer
	case b.Preview == "":
		return noPreviewAtDeezer
	}
	return ""
}

func (d *Previews) track(ctx context.Context, path string) (deezerTrackBody, error) {
	raw, err := d.get(ctx, d.baseURL+path, d.trackAnswer, isDeezerQuota)
	if err != nil {
		return deezerTrackBody{}, err
	}
	var body deezerTrackBody
	if err := json.Unmarshal(raw, &body); err != nil {
		return deezerTrackBody{}, fmt.Errorf("decode deezer %s: %w", path, err)
	}
	if body.Error != nil && body.Error.Code != deezerNoDataCode {
		return deezerTrackBody{}, fmt.Errorf("deezer %s: error code %d", path, body.Error.Code)
	}
	return body, nil
}

func (d *Previews) fingerprintPreview(ctx context.Context, previewURL string) ([]uint32, error) {
	audio, err := d.get(ctx, previewURL, d.previewAudio, noQuotaBody)
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", previewFilePrefix)
	if err != nil {
		return nil, fmt.Errorf("create scratch dir: %w", err)
	}
	defer func() { _ = os.RemoveAll(dir) }()
	file := filepath.Join(dir, "preview.mp3")
	if err := os.WriteFile(file, audio, 0o600); err != nil {
		return nil, fmt.Errorf("write preview: %w", err)
	}
	r0, err := d.printer.Print(ctx, file)
	if err != nil {
		return r0, fmt.Errorf("fingerprint audio: %w", err)
	}
	return r0, nil
}

func noQuotaBody(int, []byte) bool { return false }

func isDeezerQuota(_ int, body []byte) bool {
	var parsed deezerTrackBody
	return json.Unmarshal(body, &parsed) == nil && parsed.Error != nil && parsed.Error.Code == deezerQuotaCode
}

type bodyRead func(ctx context.Context, target string) (status int, body []byte, err error)

func (d *Previews) trackAnswer(ctx context.Context, target string) (int, []byte, error) {
	status, body, err := outbound.GetBytesCapped(ctx, d.client, target, deezerTrackCap, asAltune())
	return status, body, readFailure(target, err)
}

func (d *Previews) previewAudio(ctx context.Context, target string) (int, []byte, error) {
	status, body, err := outbound.GetBytesPrefix(ctx, d.client, target, previewAudioCap, asAltune())
	return status, body, readFailure(target, err)
}

func asAltune() outbound.ReqOption { return outbound.WithHeader("User-Agent", deezerUserAgent) }

func readFailure(target string, err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("deezer %s: %w", target, err)
}

func (d *Previews) get(ctx context.Context, target string, read bodyRead, isThrottled func(int, []byte) bool) ([]byte, error) {
	for attempt := 1; attempt <= deezerAttempts; attempt++ {
		status, body, err := d.getOnce(ctx, target, read)
		switch {
		case err != nil:
			return nil, err
		case status == http.StatusTooManyRequests:
			d.pause.extendTo(d.now().Add(d.backoff.Ceiling(1)))
			return nil, ErrDeezerThrottled
		case isThrottled(status, body):
			d.pause.extendTo(d.now().Add(d.backoff.Ceiling(attempt)))
		case status != http.StatusOK:
			return nil, fmt.Errorf("deezer %s: status %d", target, status)
		default:
			return body, nil
		}
	}
	return nil, ErrDeezerThrottled
}

func (d *Previews) awaitTurn(ctx context.Context) error {
	if err := d.sleep(ctx, d.pause.remaining()); err != nil {
		return fmt.Errorf("wait out the deezer pause: %w", err)
	}
	return nil
}

func (d *Previews) getOnce(ctx context.Context, target string, read bodyRead) (int, []byte, error) {
	if err := d.awaitTurn(ctx); err != nil {
		return 0, nil, err
	}
	status, body, err := read(ctx, target)
	var statusErr outbound.StatusError
	switch {
	case errors.As(err, &statusErr):
		return status, body, nil
	case err != nil:
		return 0, nil, err
	}
	return status, body, nil
}
