package store

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/catalog"
	"altune/api/search/internal/ports"
	"altune/api/shared/clock"
	"altune/api/shared/logging"
	"altune/api/shared/random"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	artistcore "altune/api/search/internal/core/artist"
	findcore "altune/api/search/internal/core/find"
	storecore "altune/api/search/internal/core/store"
)

var (
	ErrCatalogRequired = errors.New("search store fill: a catalog is required")
	ErrLocalRequired   = errors.New("search store fill: the local catalog mirror is required")
	ErrListensRequired = errors.New("search store fill: a listen count source is required")
	ErrCoversRequired  = errors.New("search store fill: a cover source is required")
	ErrCreditsRequired = errors.New("search store fill: a copyright source is required")
	ErrAlbumsRequired  = errors.New("search store fill: an album search is required")
	ErrLaneRequired    = errors.New("search store fill: a lane is required")
	ErrJitterRequired  = errors.New("search store fill: a jitter source is required")
)

type FillerDeps struct {
	Local   ports.LocalCatalog
	Remote  ports.RemoteCatalog
	Listens ports.Listens
	Covers  ports.Covers
	Credits ports.Credits
	Albums  ports.AlbumFinder
	Facts   ports.StoreFacts
	Queue   ports.StoreQueue
	Lane    ports.FillLane
	Now     clock.Func
	Jitter  random.Unit
	Logger  *slog.Logger
}

type Filler struct {
	d           FillerDeps
	mu          sync.Mutex
	pausedUntil time.Time
	refusals    int
}

func NewFiller(d FillerDeps) (*Filler, error) {
	switch {
	case d.Local == nil:
		return nil, ErrLocalRequired
	case d.Remote == nil:
		return nil, ErrCatalogRequired
	case d.Listens == nil:
		return nil, ErrListensRequired
	case d.Covers == nil:
		return nil, ErrCoversRequired
	case d.Credits == nil:
		return nil, ErrCreditsRequired
	case d.Albums == nil:
		return nil, ErrAlbumsRequired
	case d.Facts == nil:
		return nil, ErrFactsRequired
	case d.Queue == nil:
		return nil, ErrQueueRequired
	case d.Lane == nil:
		return nil, ErrLaneRequired
	case d.Now == nil:
		return nil, ErrClockRequired
	case d.Jitter == nil:
		return nil, ErrJitterRequired
	case d.Logger == nil:
		return nil, ErrLoggerRequired
	}
	return &Filler{d: d}, nil
}

func (f *Filler) Fill(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.d.Now()
	due, err := f.d.Queue.Due(ctx, now, storecore.LocalBatch)
	if err != nil {
		return fmt.Errorf("search store fill: read the queue: %w", err)
	}
	tick := fillTick{outsideOpen: !now.Before(f.pausedUntil)}
	for _, item := range due {
		if err := f.step(ctx, &tick, item, now); err != nil {
			return err
		}
		if tick.localDone && !tick.outsideOpen {
			return nil
		}
	}
	return nil
}

type fillTick struct {
	local       int
	localDone   bool
	outsideOpen bool
}

func (f *Filler) step(ctx context.Context, tick *fillTick, item storecore.Queued, now time.Time) error {
	stored, err := f.d.Facts.Stored(ctx, item.Wanted.Key)
	if err != nil {
		return fmt.Errorf("search store fill: read the store: %w", err)
	}
	task := storecore.Next(item, stored, now)
	if !storecore.Local(item.Wanted.Key.Kind, task) {
		return f.outside(ctx, tick, item, task, now)
	}
	if tick.localDone || (tick.local > 0 && f.d.Now().Sub(now) >= storecore.LocalBudget) {
		tick.localDone = true
		return nil
	}
	tick.local++
	if task.Kind == storecore.TaskDone {
		return f.finish(ctx, item.Wanted.Key)
	}
	if err := f.runLocal(ctx, item, task, now); err != nil {
		return f.settle(ctx, item, task, now, err)
	}
	return nil
}

func (f *Filler) outside(ctx context.Context, tick *fillTick, item storecore.Queued, task storecore.Task, now time.Time) error {
	if !tick.outsideOpen {
		return nil
	}
	tick.outsideOpen = false
	return f.settle(ctx, item, task, now, f.run(ctx, item, task, now))
}

func (f *Filler) runLocal(ctx context.Context, item storecore.Queued, task storecore.Task, now time.Time) error {
	wanted := item.Wanted
	linked := false
	var err error
	if task.Kind == storecore.TaskChannel {
		linked, err = f.channel(ctx, wanted, now)
	}
	if err != nil || linked {
		return err
	}
	candidates, err := f.localCandidates(ctx, wanted)
	if err != nil {
		return failed("read the mirror's candidates", err)
	}
	return failed("save the link", f.d.Facts.SaveLink(ctx, wanted.Key, storecore.Decide(wanted, storecore.NoChannel, candidates), now))
}

func (f *Filler) localCandidates(ctx context.Context, wanted storecore.Wanted) ([]storecore.Candidate, error) {
	if wanted.Key.Kind == findcore.KindArtist {
		return f.d.Local.ArtistsNamed(ctx, wanted.Title)
	}
	return f.d.Local.AlbumCandidates(ctx, wanted)
}

func (f *Filler) settle(ctx context.Context, item storecore.Queued, task storecore.Task, now time.Time, err error) error {
	var refused *storecore.RefusedError
	switch {
	case err == nil:
		f.refusals = 0
		return nil
	case errors.Is(err, storecore.ErrBusy):
		return nil
	case errors.Is(err, catalog.ErrNotLoaded):
		return f.waitForMirror(ctx, item, now)
	case errors.As(err, &refused):
		f.refusals++
		f.pausedUntil = storecore.RetryAt(now, refused.RetryAfter, f.refusals, f.d.Jitter())
		f.d.Logger.InfoContext(ctx, "search.store.fill_refused", slog.Int("task", int(task.Kind)), slog.Time("until", f.pausedUntil))
		return nil
	}
	tries := item.Tries + 1
	key := item.Wanted.Key
	f.d.Logger.WarnContext(ctx, "search.store.fill_failed", slog.Int("task", int(task.Kind)), slog.Int("tries", tries), slog.String(logging.KeyError, err.Error()))
	if storecore.GiveUp(tries) && task.Kind == storecore.TaskAppearanceLink {
		return f.appearanceFailed(ctx, key, task.Appearance, now)
	}
	if storecore.GiveUp(tries) {
		return f.finish(ctx, key)
	}
	if err := f.d.Queue.Postpone(ctx, key, storecore.RetryAt(now, 0, tries, f.d.Jitter()), tries); err != nil {
		return fmt.Errorf("search store fill: postpone: %w", err)
	}
	return nil
}

func (f *Filler) appearanceFailed(ctx context.Context, key storecore.Key, candidate storecore.AppearanceCandidate, now time.Time) error {
	link, err := artistcore.NewAppearanceLink(artistcore.AppearanceFailed, artistcore.AlbumHit{})
	if err != nil {
		return fmt.Errorf("search store fill: mark an appearance failed: %w", err)
	}
	if err := f.d.Facts.SaveAppearanceLink(ctx, key.YouTube, candidate.Collection, link, now); err != nil {
		return fmt.Errorf("search store fill: mark an appearance failed: %w", err)
	}
	if err := f.d.Queue.Postpone(ctx, key, now, 0); err != nil {
		return fmt.Errorf("search store fill: postpone: %w", err)
	}
	return nil
}

func (f *Filler) waitForMirror(ctx context.Context, item storecore.Queued, now time.Time) error {
	if err := f.d.Queue.Postpone(ctx, item.Wanted.Key, now.Add(storecore.MirrorWait), item.Tries); err != nil {
		return fmt.Errorf("search store fill: wait for the mirror's first load: %w", err)
	}
	return nil
}

func (f *Filler) finish(ctx context.Context, key storecore.Key) error {
	if err := f.d.Queue.Finish(ctx, key); err != nil {
		return fmt.Errorf("search store fill: finish: %w", err)
	}
	return nil
}

func (f *Filler) run(ctx context.Context, item storecore.Queued, task storecore.Task, now time.Time) error {
	outside := f.d.Lane.Enter(ctx)
	switch task.Kind {
	case storecore.TaskSearch:
		return f.search(ctx, outside, item.Wanted, now)
	case storecore.TaskDetail:
		return f.detail(ctx, outside, task.Of[0], now)
	case storecore.TaskReleases:
		return f.releases(ctx, outside, task.Of[0], now)
	case storecore.TaskListens:
		return f.listens(ctx, outside, item.Wanted.Key.Kind, task.Of, now)
	case storecore.TaskCover:
		return f.cover(ctx, outside, task.Of[0], now)
	case storecore.TaskCopyright:
		return f.copyright(ctx, outside, task.Barcode, now)
	case storecore.TaskAppearances:
		return f.appearances(ctx, outside, item.Wanted, task.Apple, now)
	case storecore.TaskAppearanceLink:
		return f.appearanceLink(ctx, outside, item.Wanted.Key.YouTube, task.Appearance, now)
	case storecore.TaskDone, storecore.TaskChannel:
	}
	return nil
}

func failed(step string, err error) error {
	if err != nil {
		return fmt.Errorf("%s: %w", step, err)
	}
	return nil
}

func (f *Filler) channel(ctx context.Context, wanted storecore.Wanted, now time.Time) (bool, error) {
	channel, err := f.d.Local.ArtistOfChannel(ctx, wanted.Key.YouTube)
	if err != nil {
		return false, failed("read the artist of a channel", err)
	}
	found := channel != storecore.NoChannel
	if found {
		err = f.d.Facts.SaveLink(ctx, wanted.Key, storecore.Decide(wanted, channel, nil), now)
	}
	if err != nil {
		return false, failed("save the channel link", err)
	}
	return found, failed("mark the channel checked", f.d.Queue.CheckedChannel(ctx, wanted.Key))
}

func (f *Filler) search(ctx, outside context.Context, wanted storecore.Wanted, now time.Time) error {
	candidates, err := f.d.Remote.RecordingCandidates(outside, wanted)
	if err != nil {
		return failed("search the catalog", err)
	}
	return failed("save the link", f.d.Facts.SaveLink(ctx, wanted.Key, storecore.Decide(wanted, storecore.NoChannel, candidates), now))
}

func (f *Filler) releases(ctx, outside context.Context, group core.MusicBrainzID, now time.Time) error {
	releases, err := f.d.Remote.Releases(outside, group)
	if err != nil {
		return failed("ask the releases", err)
	}
	return failed("save the releases", f.d.Facts.SaveReleases(ctx, group, storecore.ReleasesOf(releases), now))
}

func (f *Filler) listens(ctx, outside context.Context, kind findcore.Kind, ids []core.MusicBrainzID, now time.Time) error {
	counts, err := f.d.Listens.Counts(outside, kind, ids)
	if err != nil {
		return failed("ask the listen counts", err)
	}
	return failed("save the listen counts", f.d.Facts.SaveListens(ctx, counts, now))
}

func (f *Filler) cover(ctx, outside context.Context, group core.MusicBrainzID, now time.Time) error {
	cover, err := f.d.Covers.Front(outside, group)
	if err != nil {
		return failed("ask the cover", err)
	}
	return failed("save the cover", f.d.Facts.SaveCover(ctx, group, cover, now))
}

func (f *Filler) copyright(ctx, outside context.Context, barcode storecore.Barcode, now time.Time) error {
	copyright, err := f.d.Credits.Copyright(outside, barcode)
	if err != nil {
		return failed("ask the copyright", err)
	}
	return failed("save the copyright", f.d.Facts.SaveCopyright(ctx, barcode, copyright, now))
}

func (f *Filler) appearances(ctx, outside context.Context, wanted storecore.Wanted, apple storecore.AppleArtistID, now time.Time) error {
	if !apple.Valid() {
		return failed("save the appearances", f.d.Facts.SaveAppearances(ctx, wanted.Key.YouTube, nil, now))
	}
	songs, err := f.d.Credits.ArtistSongs(outside, apple)
	if err != nil {
		return failed("ask the artist's Apple songs", err)
	}
	return failed("save the appearances", f.d.Facts.SaveAppearances(ctx, wanted.Key.YouTube, storecore.CandidatesOf(apple, wanted.Title, songs), now))
}

func (f *Filler) appearanceLink(ctx, outside context.Context, channel core.ProviderExternalID, candidate storecore.AppearanceCandidate, now time.Time) error {
	hits, err := f.d.Albums.FindAlbums(outside, artistcore.QueryOf(candidate))
	if err != nil {
		return failed("search the albums of an appearance", err)
	}
	link := artistcore.DecideAppearance(candidate, hits)
	return failed("save the link of an appearance", f.d.Facts.SaveAppearanceLink(ctx, channel, candidate.Collection, link, now))
}

func (f *Filler) detail(ctx, outside context.Context, id core.MusicBrainzID, now time.Time) error {
	recording, err := f.d.Remote.Recording(outside, id)
	if err != nil {
		return failed("ask the recording", err)
	}
	return failed("save the recording", f.d.Facts.SaveRecording(ctx, recording, now))
}
