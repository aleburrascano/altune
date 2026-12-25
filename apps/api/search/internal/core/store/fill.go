package store

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"time"
)

const (
	FactsLast   = 30 * 24 * time.Hour
	UnknownLast = 7 * 24 * time.Hour
	QueueCap    = 20_000
	MaxTries    = 8
	MirrorWait  = time.Hour
)

type Barcode string

func (b Barcode) Valid() bool {
	if len(b) < 8 || len(b) > 14 {
		return false
	}
	for _, r := range b {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

type Fetched struct {
	at    time.Time
	known bool
}

func FetchedAt(at time.Time) Fetched { return Fetched{at: at, known: true} }

func (f Fetched) FreshAt(now time.Time) bool { return f.known && now.Sub(f.at) < FactsLast }

func (f Fetched) At() (time.Time, bool) { return f.at, f.known }

type Queued struct {
	Wanted         Wanted
	Tries          int
	ChannelChecked bool
}

type StoredLink struct {
	Link    Link
	Version int
	At      time.Time
}

type Stored struct {
	Link        StoredLink
	HasLink     bool
	Details     map[core.MusicBrainzID]Fetched
	Releases    Fetched
	Barcode     Barcode
	Listens     map[core.MusicBrainzID]Fetched
	Cover       Fetched
	Copyright   Fetched
	Appearances StoredAppearances
	Missing     bool
}

type TaskKind int

const (
	TaskDone TaskKind = iota + 1
	TaskChannel
	TaskSearch
	TaskDetail
	TaskReleases
	TaskListens
	TaskCover
	TaskCopyright
	TaskAppearances
	TaskAppearanceLink
)

type Task struct {
	Kind       TaskKind
	Of         []core.MusicBrainzID
	Barcode    Barcode
	Apple      AppleArtistID
	Appearance AppearanceCandidate
}

func Fresh(link StoredLink, now time.Time) bool {
	if link.Version != RuleVersion {
		return false
	}
	last := UnknownLast
	if link.Link.Outcome() == OutcomeLinked {
		last = FactsLast
	}
	return now.Sub(link.At) < last
}

func Next(queued Queued, stored Stored, now time.Time) Task {
	kind := queued.Wanted.Key.Kind
	if !stored.HasLink || !Fresh(stored.Link, now) || (stored.Missing && kind != find.KindTrack) {
		return linkTask(queued)
	}
	members := stored.Link.Link.Members()
	if len(members) == 0 {
		return Task{Kind: TaskDone}
	}
	if id, ok := firstStale(members, stored.Details, now); ok && kind == find.KindTrack {
		return Task{Kind: TaskDetail, Of: []core.MusicBrainzID{id}}
	}
	if kind == find.KindAlbum && !stored.Releases.FreshAt(now) {
		return Task{Kind: TaskReleases, Of: members[:1]}
	}
	if stale := allStale(members, stored.Listens, now); len(stale) > 0 {
		return Task{Kind: TaskListens, Of: stale}
	}
	if kind == find.KindArtist {
		return appearancesTask(stored.Appearances, now)
	}
	if kind != find.KindAlbum {
		return Task{Kind: TaskDone}
	}
	if !stored.Cover.FreshAt(now) {
		return Task{Kind: TaskCover, Of: members[:1]}
	}
	if stored.Barcode != "" && !stored.Copyright.FreshAt(now) {
		return Task{Kind: TaskCopyright, Barcode: stored.Barcode}
	}
	return Task{Kind: TaskDone}
}

func appearancesTask(appearances StoredAppearances, now time.Time) Task {
	if !appearances.Checked.FreshAt(now) {
		return Task{Kind: TaskAppearances, Apple: appearances.Apple}
	}
	for _, a := range appearances.Candidates {
		if AppearanceDue(a, now) {
			return Task{Kind: TaskAppearanceLink, Appearance: a.Candidate}
		}
	}
	return Task{Kind: TaskDone}
}

func linkTask(queued Queued) Task {
	if queued.Wanted.Key.Kind == find.KindArtist && !queued.ChannelChecked {
		return Task{Kind: TaskChannel}
	}
	return Task{Kind: TaskSearch}
}

func firstStale(ids []core.MusicBrainzID, fetched map[core.MusicBrainzID]Fetched, now time.Time) (core.MusicBrainzID, bool) {
	stale := allStale(ids, fetched, now)
	if len(stale) == 0 {
		return "", false
	}
	return stale[0], true
}

func allStale(ids []core.MusicBrainzID, fetched map[core.MusicBrainzID]Fetched, now time.Time) []core.MusicBrainzID {
	var stale []core.MusicBrainzID
	for _, id := range ids {
		if !fetched[id].FreshAt(now) {
			stale = append(stale, id)
		}
	}
	return stale
}

func GiveUp(tries int) bool { return tries >= MaxTries }

const (
	LocalBudget = 200 * time.Millisecond
	LocalBatch  = 20
)

func Local(kind find.Kind, task Task) bool {
	switch task.Kind {
	case TaskDone:
		return true
	case TaskChannel, TaskSearch:
		return kind != find.KindTrack
	case TaskDetail, TaskReleases, TaskListens, TaskCover, TaskCopyright, TaskAppearances, TaskAppearanceLink:
	}
	return false
}
