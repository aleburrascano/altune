package soundcloud_test

import (
	"altune/api/download/internal/adapters/soundcloud"
	"testing"
)

func TestIsHost_RefusesALookalike(t *testing.T) {
	hosts := map[string]bool{
		"soundcloud.com": true, "SoundCloud.com": true, "api.soundcloud.com": true,
		"notsoundcloud.com": false, "soundcloud.com.evil.test": false, "": false,
	}
	for host, want := range hosts {
		if got := soundcloud.IsHost(host); got != want {
			t.Errorf("IsHost(%q) = %v, want %v", host, got, want)
		}
	}
}
