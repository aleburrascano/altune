package core

import (
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"altune/api/shared/music"
	"fmt"
	"slices"
	"strings"
	"time"
)

type TrackId = ids.TrackId

var ParseTrackId = ids.ParseTrackId

func TrackIdFromUUID(id [16]byte) TrackId { return ids.TrackIdFromUUID(id) }

type WriteGuard struct {
	Version int
	Fence   int
}

type Track struct {
	audioState

	id              TrackId
	userId          ids.UserId
	title           string
	artist          string
	album           string
	duration        music.TrackLength
	addedAt         time.Time
	artworkURL      *string
	dedupKey        string
	idempotencyKey  *string
	year            *int
	genre           *string
	trackNumber     *int
	albumArtist     *string
	isrc            *string
	featuredArtists []FeaturedArtist

	catalogDuration     music.TrackLength
	catalogMBID         *MBID
	catalogExplicit     *bool
	catalogSources      []CatalogSource
	audioLengthMismatch bool

	version int

	relabelled bool
}

const maxTrackTextLength = 300

func TrackLengthOf(seconds float64) (music.TrackLength, error) {
	length, err := music.TrackLengthOf(seconds)
	if err != nil {
		return music.TrackLength{}, NewValidationError("duration_seconds must be a finite number of seconds from 0 to 7 days")
	}
	return length, nil
}

func trackTextTooLongError(field string) error {
	return NewValidationError(fmt.Sprintf("track %s exceeds %d characters", field, maxTrackTextLength))
}

func ValidateText(value, field string) error {
	if strings.ContainsRune(value, '\x00') {
		return NewValidationError(field + " must not contain a NUL byte")
	}
	return nil
}

type NewTrackInput struct {
	UserId          ids.UserId
	Title           string
	Artist          string
	Album           string
	ArtworkURL      *string
	Year            *Year
	Genre           *string
	TrackNumber     *TrackNumber
	ISRC            *string
	FeaturedArtists []FeaturedArtist
	IdempotencyKey  *string
	AlbumArtist     *string
}

func NewTrack(in NewTrackInput, wallClock clock.Func, source ids.Source) (*Track, error) {
	if wallClock == nil {
		return nil, ErrTrackTimestampClockRequired
	}
	if source == nil {
		return nil, ErrIDSourceRequired
	}
	title := strings.TrimSpace(in.Title)
	if err := validateTrackText(title, "title"); err != nil {
		return nil, err
	}
	artist := canonicalizeField(in.Artist)
	if err := validateTrackText(artist, "artist"); err != nil {
		return nil, err
	}
	resolved := resolveAlbum(in.Album, title)
	if err := validateTrackText(resolved, "album"); err != nil {
		return nil, err
	}
	if err := validateNewTrackExtras(in); err != nil {
		return nil, err
	}
	now := wallClock().UTC()
	track := &Track{
		id:              source.NewTrackId(),
		userId:          in.UserId,
		title:           title,
		artist:          artist,
		album:           resolved,
		addedAt:         now,
		audioState:      audioState{downloadStatus: AcquisitionPending, acquisitionStartedAt: &now},
		dedupKey:        computeDedupKey(title, artist, resolved),
		artworkURL:      in.ArtworkURL,
		year:            optionalInt(in.Year),
		genre:           in.Genre,
		trackNumber:     optionalInt(in.TrackNumber),
		isrc:            in.ISRC,
		featuredArtists: in.FeaturedArtists,
		idempotencyKey:  in.IdempotencyKey,
	}
	if in.AlbumArtist != nil {
		track.SetAlbumArtist(*in.AlbumArtist)
	}
	return track, nil
}

func validateNewTrackExtras(in NewTrackInput) error {
	optionalText := []struct {
		value *string
		name  string
	}{
		{in.ArtworkURL, "artwork_url"},
		{in.Genre, "genre"},
		{in.AlbumArtist, "album_artist"},
		{in.ISRC, "isrc"},
	}
	for _, f := range optionalText {
		if err := validateOptionalTrackText(f.value, f.name); err != nil {
			return fmt.Errorf("validate optional track text: %w", err)
		}
	}
	if err := ValidateFeaturedArtists(in.FeaturedArtists); err != nil {
		return fmt.Errorf("validate featured artists: %w", err)
	}
	if in.IdempotencyKey != nil {
		return ValidateIdempotencyKey(*in.IdempotencyKey)
	}
	return nil
}

func validateTrackText(value, field string) error {
	if value == "" {
		return NewValidationError("track " + field + " required")
	}
	if err := ValidateText(value, "track "+field); err != nil {
		return err
	}
	if len(value) > maxTrackTextLength {
		return trackTextTooLongError(field)
	}
	return nil
}

func validateOptionalTrackText(value *string, field string) error {
	if value == nil {
		return nil
	}
	if err := ValidateText(*value, "track "+field); err != nil {
		return err
	}
	if len(*value) > maxTrackTextLength {
		return trackTextTooLongError(field)
	}
	return nil
}

func resolveAlbum(album, title string) string {
	album = canonicalizeField(album)
	if album == "" {
		return title
	}
	return album
}

func (t *Track) SetAlbum(album string) {
	t.album = resolveAlbum(album, t.title)
	t.dedupKey = computeDedupKey(t.title, t.artist, t.album)
}

func (t *Track) SetAlbumArtist(albumArtist string) {
	canonical := canonicalizeField(albumArtist)
	if canonical == "" {
		t.albumArtist = nil
		return
	}
	t.albumArtist = &canonical
}

type DownloadProvenance = music.DownloadProvenance

const (
	ProvenanceVerified     = music.ProvenanceVerified
	ProvenanceCorroborated = music.ProvenanceCorroborated
	ProvenanceBestEffort   = music.ProvenanceBestEffort
)

func OptionalTrackLength(seconds *float64) (music.TrackLength, error) {
	if seconds == nil {
		return music.TrackLength{}, nil
	}
	return TrackLengthOf(*seconds)
}

func (t *Track) SetDuration(length music.TrackLength) {
	if length.Known() {
		t.duration = length
	}
}

func (t *Track) SetCatalogDuration(length music.TrackLength) {
	if length.Known() {
		t.catalogDuration = length
		t.duration = length
	}
}

func (t *Track) setCatalogMBID(mbid *MBID) error {
	if mbid == nil {
		return nil
	}
	normalized, err := NormalizeCatalogMBID(*mbid)
	if err != nil {
		return err
	}
	t.catalogMBID = &normalized
	return nil
}

func (t *Track) SetCatalogIdentity(mbid *MBID, explicit *bool, sources []CatalogSource) error {
	if err := t.setCatalogMBID(mbid); err != nil {
		return err
	}
	unique, err := NormalizeCatalogSources(sources)
	if err != nil {
		return err
	}
	t.catalogExplicit = explicit
	t.catalogSources = unique
	return nil
}

func (t *Track) RecordAudioLength(measured music.TrackLength) bool {
	if !t.catalogDuration.Known() || !measured.Known() {
		return false
	}
	t.audioLengthMismatch = !t.catalogDuration.SameRecording(measured)
	return true
}

func (t *Track) AdoptISRC(isrc string) {
	if isrc == "" || (t.isrc != nil && *t.isrc != "") {
		return
	}
	t.isrc = &isrc
}

type recordingLabel struct {
	mbid  MBID
	title string
	album string
}

func validateRecordingLabel(mbid MBID, title, album string) (recordingLabel, error) {
	normalizedMBID, err := NormalizeCatalogMBID(mbid)
	if err != nil {
		return recordingLabel{}, err
	}
	title = strings.TrimSpace(title)
	if err := validateTrackText(title, "title"); err != nil {
		return recordingLabel{}, err
	}
	resolved := resolveAlbum(album, title)
	if err := validateTrackText(resolved, "album"); err != nil {
		return recordingLabel{}, err
	}
	return recordingLabel{mbid: normalizedMBID, title: title, album: resolved}, nil
}

func validateOptionalYear(year int, wallClock clock.Func) error {
	if year == 0 {
		return nil
	}
	_, err := NewYear(year, wallClock())
	return err
}

func (t *Track) RelabelAsRecording(mbid MBID, title, album string, year int, isrc string, duration music.TrackLength, wallClock clock.Func) error {
	if wallClock == nil {
		return ErrTrackTimestampClockRequired
	}
	label, err := validateRecordingLabel(mbid, title, album)
	if err != nil {
		return err
	}
	if err := validateOptionalYear(year, wallClock); err != nil {
		return err
	}
	t.title = label.title
	t.album = label.album
	t.dedupKey = computeDedupKey(label.title, t.artist, label.album)
	t.catalogMBID = &label.mbid
	t.year, t.isrc, t.catalogDuration = nil, nil, music.TrackLength{}
	t.setRelabelOptionals(year, isrc, duration)
	t.relabelled = true
	return nil
}

func (t *Track) FillTrackNumber(n TrackNumber) bool {
	if t.trackNumber != nil {
		return false
	}
	value := n.Int()
	t.trackNumber = &value
	return true
}

func optionalInt[T ~int](v *T) *int {
	if v == nil {
		return nil
	}
	n := int(*v)
	return &n
}

func (t *Track) setRelabelOptionals(year int, isrc string, duration music.TrackLength) {
	if year != 0 {
		t.year = &year
	}
	if isrc != "" {
		t.isrc = &isrc
	}
	t.catalogDuration = duration
}

func (t *Track) Relabelled() bool {
	return t.relabelled
}

func TotalDurationSeconds(tracks []*Track) float64 {
	total := 0.0
	for _, t := range tracks {
		total += t.duration.Seconds()
	}
	return total
}

func clonePtr[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func (t *Track) ID() TrackId { return t.id }

func (t *Track) UserId() ids.UserId { return t.userId }

func (t *Track) Title() string { return t.title }

func (t *Track) Artist() string { return t.artist }

func (t *Track) Album() string { return t.album }

func (t *Track) Duration() music.TrackLength { return t.duration }

func (t *Track) AddedAt() time.Time { return t.addedAt }

func (t *Track) ArtworkURL() *string { return clonePtr(t.artworkURL) }

func (t *Track) DedupKey() string { return t.dedupKey }

func (t *Track) IdempotencyKey() *string { return clonePtr(t.idempotencyKey) }

func (t *Track) Year() *int { return clonePtr(t.year) }

func (t *Track) Genre() *string { return clonePtr(t.genre) }

func (t *Track) TrackNumber() *int { return clonePtr(t.trackNumber) }

func (t *Track) AlbumArtist() *string { return clonePtr(t.albumArtist) }

func (t *Track) AlbumGroupArtist() string {
	if t.albumArtist != nil {
		return *t.albumArtist
	}
	return t.artist
}

func (t *Track) ISRC() *string { return clonePtr(t.isrc) }

func (t *Track) FeaturedArtists() []FeaturedArtist { return slices.Clone(t.featuredArtists) }

func (t *Track) CatalogDuration() music.TrackLength { return t.catalogDuration }

func (t *Track) CatalogMBID() *MBID { return clonePtr(t.catalogMBID) }

func (t *Track) CatalogExplicit() *bool { return clonePtr(t.catalogExplicit) }

func (t *Track) CatalogSources() []CatalogSource { return slices.Clone(t.catalogSources) }

func (t *Track) AudioLengthMismatch() bool { return t.audioLengthMismatch }

func (t *Track) Version() int { return t.version }

func (t *Track) RecordVersion(version int) { t.version = version }

func (t *Track) Snapshot() TrackSnapshot {
	return TrackSnapshot{
		ID:                   t.id,
		UserId:               t.userId,
		Title:                t.title,
		Artist:               t.artist,
		Album:                t.album,
		Duration:             t.duration,
		AddedAt:              t.addedAt,
		ArtworkURL:           t.ArtworkURL(),
		DownloadStatus:       t.downloadStatus,
		DedupKey:             t.dedupKey,
		IdempotencyKey:       t.IdempotencyKey(),
		Year:                 t.Year(),
		Genre:                t.Genre(),
		TrackNumber:          t.TrackNumber(),
		AlbumArtist:          t.AlbumArtist(),
		ISRC:                 t.ISRC(),
		AudioRef:             t.AudioRef(),
		AudioVersion:         t.audioVersion,
		FailureReason:        t.FailureReason(),
		FeaturedArtists:      t.FeaturedArtists(),
		DownloadProvenance:   t.DownloadProvenance(),
		AudioSourceURL:       t.AudioSourceURL(),
		ConfidenceScore:      t.ConfidenceScore(),
		EvidenceJSON:         t.EvidenceJSON(),
		CatalogDuration:      t.catalogDuration,
		CatalogMBID:          t.CatalogMBID(),
		CatalogExplicit:      t.CatalogExplicit(),
		CatalogSources:       t.CatalogSources(),
		AudioLengthMismatch:  t.audioLengthMismatch,
		AcquisitionStartedAt: t.AcquisitionStartedAt(),
		Version:              t.version,
		AcquisitionFence:     t.acquisitionFence,
	}
}
