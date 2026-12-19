package youtube_test

import (
	"altune/api/download/internal/adapters/youtube"
	"altune/api/download/internal/core"
	"reflect"
	"testing"
)

func TestChannelFactsOf_ReadsYouTubesNamingOfAChannel(t *testing.T) {
	cases := map[string]core.ChannelFacts{
		"":                    {},
		"The Weeknd":          {OwnerKeys: []string{"theweeknd"}},
		"The Weeknd - Topic":  {OwnerKeys: []string{"theweeknd"}, IsGenerated: true},
		"TheWeekndVEVO":       {OwnerKeys: []string{"theweekndvevo", "theweeknd"}, IsLabelNetwork: true},
		"A$AP Rocky Official": {OwnerKeys: []string{"asaprockyofficial", "asaprocky"}},
		"Vevo Sessions":       {OwnerKeys: []string{"vevosessions"}, IsLabelNetwork: true},
		"Hot Topic":           {OwnerKeys: []string{"hottopic"}},
	}
	for channel, want := range cases {
		if got := youtube.ChannelFactsOf(channel); !reflect.DeepEqual(got, want) {
			t.Errorf("ChannelFactsOf(%q) = %+v, want %+v", channel, got, want)
		}
	}
}
