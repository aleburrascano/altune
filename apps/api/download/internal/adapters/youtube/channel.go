package youtube

import (
	"altune/api/download/internal/core"
	"strings"
)

const (
	generatedSuffix = "- Topic"
	labelNetwork    = "vevo"
)

var ownerSuffixes = []string{labelNetwork, "official"}

func ChannelFactsOf(channel string) core.ChannelFacts {
	if channel == "" {
		return core.ChannelFacts{}
	}
	owner := core.CompactCreditKey(strings.TrimSuffix(channel, generatedSuffix))
	facts := core.ChannelFacts{
		OwnerKeys:      []string{owner},
		IsGenerated:    strings.HasSuffix(channel, generatedSuffix),
		IsLabelNetwork: strings.Contains(strings.ToLower(channel), labelNetwork),
	}
	for _, suffix := range ownerSuffixes {
		if artist, ok := strings.CutSuffix(owner, suffix); ok {
			facts.OwnerKeys = append(facts.OwnerKeys, artist)
		}
	}
	return facts
}
