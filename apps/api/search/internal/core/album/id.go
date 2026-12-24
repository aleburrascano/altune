package album

import (
	"altune/api/search/internal/core"
	"regexp"
)

var idPattern = regexp.MustCompile(`^MPREb_[0-9A-Za-z_-]{11}$`)

type ID struct {
	id core.ProviderExternalID
}

func NewID(text string) (ID, error) {
	if !idPattern.MatchString(text) {
		return ID{}, ErrNotAnAlbum
	}
	return ID{id: core.ProviderExternalID(text)}, nil
}

func (i ID) ExternalID() core.ProviderExternalID { return i.id }
