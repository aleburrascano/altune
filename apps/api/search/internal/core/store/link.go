package store

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/shared/music"
	"errors"
	"slices"
)

const RuleVersion = 1

type Key struct {
	Kind    find.Kind
	YouTube core.ProviderExternalID
}

type Wanted struct {
	Key     Key
	Title   string
	Artist  string
	Length  music.TrackLength
	Release core.RecordType
}

type Candidate struct {
	MusicBrainz core.MusicBrainzID
	Title       string
	Artist      string
	Length      music.TrackLength
	Release     core.RecordType
}

type Outcome int

const (
	OutcomeNone Outcome = iota + 1
	OutcomeLinked
	OutcomeAmbiguous
)

var (
	ErrLinkedWithoutMember = errors.New("a linked outcome needs at least one MusicBrainz id")
	ErrMemberWithoutLink   = errors.New("only a linked outcome holds MusicBrainz ids")
	ErrUnknownOutcome      = errors.New("the link outcome is not linked, none or ambiguous")
)

type Link struct {
	outcome Outcome
	members []core.MusicBrainzID
}

func NewLink(outcome Outcome, members []core.MusicBrainzID) (Link, error) {
	return Link{}, nil
}

func (l Link) Outcome() Outcome { return l.outcome }

func (l Link) Members() []core.MusicBrainzID { return slices.Clone(l.members) }

type Channel struct {
	artist core.MusicBrainzID
}

var NoChannel = Channel{}

func ChannelOf(artist core.MusicBrainzID) Channel { return Channel{artist: artist} }

func Decide(wanted Wanted, channel Channel, candidates []Candidate) Link {
	return Link{}
}
