package artist

import "altune/api/search/internal/core"

type Channel struct {
	id core.ProviderExternalID
}

func NewChannel(text string) (Channel, error) {
	return Channel{}, nil
}

func (c Channel) ID() core.ProviderExternalID { return c.id }
