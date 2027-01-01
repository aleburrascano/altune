package favorite

import (
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"time"
)

type Favorite struct {
	Kind       core.ResultKind
	Key        string
	Title      string
	Subtitle   string
	ImageURL   string
	Provider   core.Provider
	ExternalID core.ProviderExternalID
	CreatedAt  time.Time
}

func (f Favorite) WithKnownSource() Favorite {
	if _, err := core.ParseProvider(string(f.Provider)); err != nil || f.ExternalID == "" {
		f.Provider, f.ExternalID = "", ""
	}
	return f
}

func FavoriteKey(kind core.ResultKind, title, subtitle string) string {
	if kind == core.ResultKindArtist {
		return music.NormalizeForMatch(title)
	}
	return music.NormalizeForMatch(subtitle) + "|" + music.NormalizeForMatch(title)
}
