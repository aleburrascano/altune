package store

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/find"
	"altune/api/shared/music"
	"errors"
	"slices"
)

const RuleVersion = 2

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
	switch {
	case outcome != OutcomeLinked && outcome != OutcomeNone && outcome != OutcomeAmbiguous:
		return Link{}, ErrUnknownOutcome
	case outcome == OutcomeLinked && len(members) == 0:
		return Link{}, ErrLinkedWithoutMember
	case outcome != OutcomeLinked && len(members) > 0:
		return Link{}, ErrMemberWithoutLink
	}
	return Link{outcome: outcome, members: slices.Clone(members)}, nil
}

func (l Link) Outcome() Outcome { return l.outcome }

func (l Link) Members() []core.MusicBrainzID { return slices.Clone(l.members) }

type Channel struct {
	artist core.MusicBrainzID
}

var NoChannel = Channel{}

func ChannelOf(artist core.MusicBrainzID) Channel { return Channel{artist: artist} }

func Decide(wanted Wanted, channel Channel, candidates []Candidate) Link {
	if wanted.Key.Kind == find.KindArtist && channel != NoChannel {
		return linked(channel.artist)
	}
	named := slices.DeleteFunc(slices.Clone(candidates), func(c Candidate) bool { return !sameName(wanted, c) })
	if len(named) == 0 {
		return Link{outcome: OutcomeNone}
	}
	switch wanted.Key.Kind {
	case find.KindTrack:
		return decideTrack(wanted, named)
	case find.KindAlbum:
		return only(slices.DeleteFunc(named, func(c Candidate) bool { return !find.SameReleaseType(wanted.Release, c.Release) }))
	case find.KindArtist:
	}
	return only(named)
}

func sameName(wanted Wanted, c Candidate) bool {
	if wanted.Key.Kind == find.KindArtist {
		return find.SameArtist(wanted.Title, c.Title)
	}
	return find.SameTitle(wanted.Title, c.Title) && find.SameArtist(wanted.Artist, c.Artist)
}

func decideTrack(wanted Wanted, named []Candidate) Link {
	if !wanted.Length.Known() {
		return Link{outcome: OutcomeAmbiguous}
	}
	near := slices.DeleteFunc(named, func(c Candidate) bool { return !c.Length.Known() || !wanted.Length.SameRecording(c.Length) })
	if len(near) == 0 {
		return Link{outcome: OutcomeNone}
	}
	ids := make([]core.MusicBrainzID, len(near))
	for i, c := range near {
		ids[i] = c.MusicBrainz
	}
	return linked(ids...)
}

func only(candidates []Candidate) Link {
	switch len(candidates) {
	case 0:
		return Link{outcome: OutcomeNone}
	case 1:
		return linked(candidates[0].MusicBrainz)
	default:
		return Link{outcome: OutcomeAmbiguous}
	}
}

func linked(ids ...core.MusicBrainzID) Link {
	members := slices.Clone(ids)
	slices.Sort(members)
	return Link{outcome: OutcomeLinked, members: slices.Compact(members)}
}
