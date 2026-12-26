package favorite

import "altune/api/search/internal/core"

const (
	Cap              = 1000
	MaxTextRunes     = 200
	MaxImageURLBytes = 2048
)

func Check(f core.Favorite) (core.Favorite, error) {
	return f, nil
}
