package music_test

import (
	"altune/api/shared/music"
	"strings"
	"testing"
)

func FuzzIdentityKeys(f *testing.F) {
	zeroWidthSpace := string(rune(0x200b))
	noBreakSpace := string(rune(0xa0))
	for _, seed := range []string{
		"Fleetwood Mac", "Beyoncé", "AC/DC", "Sigur Rós", "Guns N' Roses", "A$AP Rocky",
		"÷", "+", "×", "!!!", "???", "†††", "|", "a|b", "||",
		zeroWidthSpace, noBreakSpace + "x" + noBreakSpace, string([]byte{0xff, 0xfe}),
		"Ａｌｂｕｍ", "ǅ", "İ", "ß", "  spaced   out  ",
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, name string) {
		keys := map[string]func(string) string{
			"ArtistIdentityKey":     music.ArtistIdentityKey,
			"ExactTitleIdentityKey": music.ExactTitleIdentityKey,
		}
		for label, keyOf := range keys {
			key := keyOf(name)
			if strings.TrimSpace(name) != "" && key == "" {
				t.Fatalf("%s(%q) is empty for a non-blank name", label, name)
			}
			if again := keyOf(key); again != key {
				t.Fatalf("%s is not idempotent: key of %q is %q, key of that is %q", label, name, key, again)
			}
		}
	})
}
