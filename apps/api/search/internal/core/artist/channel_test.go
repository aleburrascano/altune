package artist_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/artist"
	"errors"
	"testing"
)

func TestNewChannel_AcceptsUCAndTwentyTwoLettersDigitsDashesOrUnderscores(t *testing.T) {
	channel, err := artist.NewChannel("UCW2SLxltqPa553qretr4_-Q")

	if err != nil || channel.ID() != core.ProviderExternalID("UCW2SLxltqPa553qretr4_-Q") {
		t.Errorf("NewChannel = %+v, %v; want the channel UCW2SLxltqPa553qretr4_-Q", channel, err)
	}
}

func TestNewChannel_RefusesAnythingElse(t *testing.T) {
	for name, text := range map[string]string{
		"empty":               "",
		"21 after UC":         "UCW2SLxltqPa553qretr4K",
		"23 after UC":         "UCW2SLxltqPa553qretr4KzQQ",
		"another prefix":      "MPREb_W2SLxltqPa553qret",
		"a lower-case prefix": "ucW2SLxltqPa553qretr4KzQ",
		"a dot":               "UCW2SLxltqPa553qretr4K.Q",
		"a space at the end":  "UCW2SLxltqPa553qretr4KzQ ",
		"a slash in the path": "UCW2SLxltqPa553qret/4KzQ",
		"a non-ASCII letter":  "UCW2SLxltqPa553qretr4Kzé",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := artist.NewChannel(text)

			if !errors.Is(err, artist.ErrNotAChannel) {
				t.Errorf("NewChannel(%q) = %v, want not a channel", text, err)
			}
		})
	}
}
