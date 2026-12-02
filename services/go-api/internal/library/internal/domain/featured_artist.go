package domain

import (
	"altune/go-api/internal/shared/music"
	"fmt"
	"strconv"
	"strings"
)

type MBID string

type DeezerID int64

type FeaturedArtist struct {
	Name     string
	MBID     MBID
	DeezerID DeezerID
	Role     string
}

const RoleFeatured = "featured"

const MaxFeaturedArtistMBIDLength = 36

func ValidateFeaturedArtist(f FeaturedArtist) error {
	if err := validateFeaturedArtistName(f.Name); err != nil {
		return err
	}
	return validateFeaturedArtistMBID(f.MBID)
}

func validateFeaturedArtistName(name string) error {
	if err := ValidateText(name, "track featured_artists name"); err != nil {
		return err
	}
	if len(name) > maxTrackTextLength {
		return trackTextTooLongError("featured_artists name")
	}
	return nil
}

func validateFeaturedArtistMBID(mbid MBID) error {
	if err := ValidateText(string(mbid), "track featured_artists mbid"); err != nil {
		return err
	}
	if len(mbid) > MaxFeaturedArtistMBIDLength {
		return NewValidationError(fmt.Sprintf("track featured_artists mbid exceeds %d characters", MaxFeaturedArtistMBIDLength))
	}
	return nil
}

func ValidateFeaturedArtists(feats []FeaturedArtist) error {
	if len(feats) > MaxFeaturedArtistsPerTrack {
		return NewValidationError("featured_artists exceeds maximum count")
	}
	for _, f := range feats {
		if err := ValidateFeaturedArtist(f); err != nil {
			return err
		}
	}
	return nil
}

func NewFeaturedArtist(name string, mbid MBID, deezerID DeezerID) (FeaturedArtist, bool) {
	name = strings.TrimSpace(name)
	if name == "" {
		return FeaturedArtist{}, false
	}
	return FeaturedArtist{
		Name:     name,
		MBID:     MBID(strings.TrimSpace(string(mbid))),
		DeezerID: deezerID,
		Role:     RoleFeatured,
	}, true
}

func NewFeaturedArtistIdentityOnly(name string, mbid MBID, deezerID DeezerID) FeaturedArtist {
	return FeaturedArtist{
		Name:     strings.TrimSpace(name),
		MBID:     MBID(strings.TrimSpace(string(mbid))),
		DeezerID: deezerID,
		Role:     RoleFeatured,
	}
}

func FeaturedArtistForQuery(name string, mbid MBID, deezerID DeezerID) FeaturedArtist {
	if fa, ok := NewFeaturedArtist(name, mbid, deezerID); ok {
		return fa
	}
	return NewFeaturedArtistIdentityOnly(name, mbid, deezerID)
}

func (f FeaturedArtist) NormalizedName() string {
	return music.FoldName(f.Name)
}

func (f FeaturedArtist) LegacyIdentityKey() string {
	if f.MBID != "" || f.DeezerID != 0 {
		return f.IdentityKey()
	}
	return "name:" + strings.ToLower(strings.Join(strings.Fields(f.Name), " "))
}

func (f FeaturedArtist) IdentityKey() string {
	if f.MBID != "" {
		return string(f.MBID)
	}
	if f.DeezerID != 0 {
		return "dz:" + strconv.FormatInt(int64(f.DeezerID), 10)
	}
	return "name:" + f.NormalizedName()
}
