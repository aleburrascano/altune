package favorite_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/favorite"
	"errors"
	"testing"
)

func withImage(raw string) favorite.Favorite {
	return favorite.Favorite{Kind: core.ResultKindAlbum, Title: "DAMN.", ImageURL: raw}
}

func TestCheck_KeepsAnHTTPSImageOrNone(t *testing.T) {
	allowed := []string{
		"",
		"https://img.example/a.jpg",
		"https://img.example/a.jpg?w=300#x",
		"HTTPS://img.example/a.jpg",
		"https://img.example:8443/a.jpg",
	}
	for _, raw := range allowed {
		t.Run("allowed "+raw, func(t *testing.T) {
			got, err := favorite.Check(withImage(raw))
			if err != nil || got.ImageURL != raw {
				t.Errorf("Check(image %q) = %q, %v, want it unchanged", raw, got.ImageURL, err)
			}
		})
	}
}

func TestCheck_RefusesAnImageThatIsNotHTTPS(t *testing.T) {
	refused := map[string]string{
		"scheme only":     "https://",
		"scheme-relative": "//img.example/a.jpg",
		"opaque":          "https:img.example/a.jpg",
		"ftp":             "ftp://img.example/a.jpg",
		"httpss":          "httpss://img.example/a.jpg",
		"leading space":   " https://img.example/a.jpg",
		"http":            "http://img.example/a.jpg",
	}
	for name, raw := range refused {
		t.Run("refused "+name, func(t *testing.T) {
			_, err := favorite.Check(withImage(raw))
			var invalid *favorite.InvalidFavoriteError
			if !errors.As(err, &invalid) {
				t.Errorf("Check(image %q) error = %v, want an invalid favourite", raw, err)
			}
		})
	}
}
