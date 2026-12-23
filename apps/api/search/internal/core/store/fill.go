package store

import (
	"altune/api/search/internal/core"
	"time"
)

const (
	FactsLast   = 30 * 24 * time.Hour
	UnknownLast = 7 * 24 * time.Hour
	QueueCap    = 20_000
	MaxTries    = 8
)

type Barcode string

type Fetched struct {
	at    time.Time
	known bool
}

func FetchedAt(at time.Time) Fetched { return Fetched{} }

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
	Link      StoredLink
	HasLink   bool
	Details   map[core.MusicBrainzID]Fetched
	Releases  Fetched
	Barcode   Barcode
	Listens   map[core.MusicBrainzID]Fetched
	Cover     Fetched
	Copyright Fetched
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
)

type Task struct {
	Kind    TaskKind
	Of      []core.MusicBrainzID
	Barcode Barcode
}

func Fresh(link StoredLink, now time.Time) bool {
	return false
}

func Next(queued Queued, stored Stored, now time.Time) Task {
	return Task{}
}

func GiveUp(tries int) bool { return false }
