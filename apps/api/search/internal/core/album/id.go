package album

import "altune/api/search/internal/core"

type ID struct {
	id core.ProviderExternalID
}

func NewID(text string) (ID, error) {
	return ID{}, nil
}

func (i ID) ExternalID() core.ProviderExternalID { return i.id }
