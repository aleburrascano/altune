package favorite

import (
	"altune/api/search/internal/core"
	"fmt"
	"unicode/utf8"
)

const (
	Cap                  = 1000
	MaxTextRunes         = 200
	MaxImageURLBytes     = 2048
	MaxExternalIDBytes   = 256
	textRefusal          = "title and subtitle must be valid UTF-8 without NUL"
	missingTitleRefusal  = "favorite needs a title"
	unknownSourceRefusal = "provider is not a known provider"
	halfSourceRefusal    = "provider and external_id must be sent together"
	unsafeImageRefusal   = "image_url must be an https URL"
)

func Check(f core.Favorite) (core.Favorite, error) {
	if err := checkText(f.Title, f.Subtitle); err != nil {
		return core.Favorite{}, err
	}
	if err := checkImageURL(f.ImageURL); err != nil {
		return core.Favorite{}, err
	}
	if err := checkSource(f.Provider, f.ExternalID); err != nil {
		return core.Favorite{}, err
	}
	f.Key = core.FavoriteKey(f.Kind, f.Title, f.Subtitle)
	if f.Key == "" || f.Key == core.FavoriteKey(f.Kind, "", "") {
		return core.Favorite{}, core.NewInvalidFavoriteError(missingTitleRefusal)
	}
	return f, nil
}

func checkText(title, subtitle string) error {
	if !core.IsStorableText(title) || !core.IsStorableText(subtitle) {
		return core.NewInvalidFavoriteError(textRefusal)
	}
	if utf8.RuneCountInString(title) > MaxTextRunes {
		return core.NewInvalidFavoriteError(fmt.Sprintf("title must be at most %d characters", MaxTextRunes))
	}
	if utf8.RuneCountInString(subtitle) > MaxTextRunes {
		return core.NewInvalidFavoriteError(fmt.Sprintf("subtitle must be at most %d characters", MaxTextRunes))
	}
	return nil
}

func checkImageURL(imageURL string) error {
	if imageURL == "" {
		return nil
	}
	if len(imageURL) > MaxImageURLBytes {
		return core.NewInvalidFavoriteError(fmt.Sprintf("image_url must be at most %d bytes", MaxImageURLBytes))
	}
	if core.SafeImageURL(imageURL) == "" {
		return core.NewInvalidFavoriteError(unsafeImageRefusal)
	}
	return nil
}

func checkSource(provider core.Provider, externalID core.ProviderExternalID) error {
	if provider == "" && externalID == "" {
		return nil
	}
	if provider == core.ProviderUnknown {
		return core.NewInvalidFavoriteError(unknownSourceRefusal)
	}
	if provider == "" || externalID == "" {
		return core.NewInvalidFavoriteError(halfSourceRefusal)
	}
	if len(externalID) > MaxExternalIDBytes || !core.IsStorableText(string(externalID)) {
		return core.NewInvalidFavoriteError(fmt.Sprintf("external_id must be valid text of at most %d bytes", MaxExternalIDBytes))
	}
	return nil
}
