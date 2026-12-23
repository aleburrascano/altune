package artist

import (
	"altune/api/search/internal/core"
	"regexp"
)

var channelPattern = regexp.MustCompile(`^UC[0-9A-Za-z_-]{22}$`)

type Channel struct {
	id core.ProviderExternalID
}

func NewChannel(text string) (Channel, error) {
	if !channelPattern.MatchString(text) {
		return Channel{}, ErrNotAChannel
	}
	return Channel{id: core.ProviderExternalID(text)}, nil
}

func (c Channel) ID() core.ProviderExternalID { return c.id }
