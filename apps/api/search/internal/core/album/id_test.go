package album_test

import (
	"altune/api/search/internal/core"
	"altune/api/search/internal/core/album"
	"errors"
	"testing"
)

func TestNewID_AcceptsMPREbAndElevenLettersDigitsDashesOrUnderscores(t *testing.T) {
	for _, text := range []string{"MPREb_mapleLow001", "MPREb_cQfvzbGlQtx", "MPREb_a-b_c-d_e-f"} {
		id, err := album.NewID(text)

		if err != nil || id.ExternalID() != core.ProviderExternalID(text) {
			t.Errorf("NewID(%q) = %q, %v; want the id kept whole", text, id.ExternalID(), err)
		}
	}
}

func TestNewID_RefusesAnythingElse(t *testing.T) {
	for _, text := range []string{
		"", "MPREb_", "MPREb_mapleLow00", "MPREb_mapleLow0012", "mpreb_mapleLow001", "OLAK5uy_mapleLow0",
		"MPREb_maple/ow001", "MPREb_maple ow001", "UCmapleSailsChannel00001", " MPREb_mapleLow001",
	} {
		id, err := album.NewID(text)

		if !errors.Is(err, album.ErrNotAnAlbum) || id != (album.ID{}) {
			t.Errorf("NewID(%q) = %q, %v; want the not an album error", text, id.ExternalID(), err)
		}
	}
}
