package core_test

import (
	"altune/api/search/internal/adapters/memory"
	"altune/api/search/internal/core"
	"altune/api/shared/music"
	"reflect"
	"testing"
)

func TestNewProviderResult(t *testing.T) {
	source := core.ProviderLink{Provider: core.ProviderDeezer, ExternalID: "123", URL: "https://deezer.com/track/123"}
	r := core.NewProviderResult(core.ResultKindTrack, "HUMBLE.", "Kendrick Lamar", "https://img/x.jpg", source, core.Extras{})

	if r.Kind != core.ResultKindTrack {
		t.Errorf("Kind = %v, want %v", r.Kind, core.ResultKindTrack)
	}
	if r.Title != "HUMBLE." || r.Subtitle != "Kendrick Lamar" || r.ImageURL != "https://img/x.jpg" {
		t.Errorf("fields not carried: %+v", r)
	}
	if r.Confidence != core.ConfidenceLow {
		t.Errorf("Confidence = %v, want ConfidenceLow (single-source default)", r.Confidence)
	}
	if len(r.Sources) != 1 || r.Sources[0] != source {
		t.Errorf("Sources = %+v, want exactly [%+v]", r.Sources, source)
	}
}

func TestNewProviderResult_KeepsProvidedExtras(t *testing.T) {
	extras := core.Extras{PreviewURL: "https://cdn/p.mp3"}
	r := core.NewProviderResult(core.ResultKindAlbum, "DAMN.", "Kendrick Lamar", "", core.ProviderLink{Provider: core.ProviderITunes}, extras)

	if r.Extras.PreviewURL != "https://cdn/p.mp3" {
		t.Errorf("provided extras must be kept, got %+v", r.Extras)
	}
}

func TestResultSignature(t *testing.T) {
	tests := []struct {
		name string
		r    core.SearchResult
		want string
	}{
		{
			name: "track with subtitle",
			r:    memory.NewResult(core.ResultKindTrack, "HUMBLE.", memory.WithSubtitle("Kendrick Lamar")),
			want: "track|humble|kendrick lamar",
		},
		{
			name: "artist with empty subtitle keeps trailing separator",
			r:    memory.NewResult(core.ResultKindArtist, "Drake"),
			want: "artist|drake|",
		},
		{
			name: "unicode normalization strips diacritics",
			r:    memory.NewResult(core.ResultKindTrack, "Déjà Vu", memory.WithSubtitle("Beyoncé")),
			want: "track|deja vu|beyonce",
		},
		{
			name: "bracketed feat segment dropped, ampersand expanded",
			r:    memory.NewResult(core.ResultKindTrack, "One Dance (feat. Wizkid & Kyla)", memory.WithSubtitle("Drake")),
			want: "track|one dance|drake",
		},
		{
			name: "zero-value kind uses the unknown prefix",
			r:    memory.NewResult(0, "X"),
			want: "unknown|x|",
		},
		{
			name: "fully empty result",
			r:    memory.NewResult(0, ""),
			want: "unknown||",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := core.ResultSignature(tt.r)
			if got != tt.want {
				t.Errorf("ResultSignature() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestResultSignature_KindDisambiguates(t *testing.T) {
	album := memory.NewResult(core.ResultKindAlbum, "DAMN.", memory.WithSubtitle("Kendrick Lamar"))
	track := memory.NewResult(core.ResultKindTrack, "DAMN.", memory.WithSubtitle("Kendrick Lamar"))
	if core.ResultSignature(album) == core.ResultSignature(track) {
		t.Errorf("album and track signatures must differ, both = %q", core.ResultSignature(album))
	}
}

func TestResultSignature_CaseAndSpacingStable(t *testing.T) {
	a := memory.NewResult(core.ResultKindTrack, "Sicko  Mode", memory.WithSubtitle("TRAVIS SCOTT"))
	b := memory.NewResult(core.ResultKindTrack, "SICKO MODE", memory.WithSubtitle("Travis Scott"))
	if core.ResultSignature(a) != core.ResultSignature(b) {
		t.Errorf("signatures must match: %q vs %q", core.ResultSignature(a), core.ResultSignature(b))
	}
}

func TestSignatureOf(t *testing.T) {
	derived := memory.NewResult(core.ResultKindTrack, "Hello", memory.WithSubtitle("Adele"))
	stamped := derived
	stamped.Signature = "stamped-wins"
	if got := core.SignatureOf(stamped); got != "stamped-wins" {
		t.Errorf("SignatureOf(stamped) = %q, want the stamped value", got)
	}
	if got, want := core.SignatureOf(derived), core.ResultSignature(derived); got != want {
		t.Errorf("SignatureOf(unstamped) = %q, want derived %q", got, want)
	}
}

func TestNewProviderResult_BlanksUnsafeImageURL(t *testing.T) {
	source := core.ProviderLink{Provider: core.ProviderDeezer, ExternalID: "1"}
	cases := map[string]string{
		"http":       "http://img.example/a.jpg",
		"javascript": "javascript:alert(1)",
		"data":       "data:image/png;base64,AAAA",
		"no host":    "https:///a.jpg",
		"unparsable": "https://a b\x7f/",
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			r := core.NewProviderResult(core.ResultKindTrack, "T", "S", raw, source, core.Extras{})
			if r.ImageURL != "" {
				t.Errorf("ImageURL = %q, want empty", r.ImageURL)
			}
		})
	}
}

func TestSafeImageURL(t *testing.T) {
	allowed := []string{
		"https://img.example/a.jpg",
		"https://img.example/a.jpg?w=300#x",
		"HTTPS://img.example/a.jpg",
		"https://img.example:8443/a.jpg",
	}
	for _, raw := range allowed {
		t.Run("allowed "+raw, func(t *testing.T) {
			if got := core.SafeImageURL(raw); got != raw {
				t.Errorf("SafeImageURL(%q) = %q, want it unchanged", raw, got)
			}
		})
	}

	refused := map[string]string{
		"empty":           "",
		"scheme only":     "https://",
		"scheme-relative": "//img.example/a.jpg",
		"opaque":          "https:img.example/a.jpg",
		"ftp":             "ftp://img.example/a.jpg",
		"httpss":          "httpss://img.example/a.jpg",
		"leading space":   " https://img.example/a.jpg",
		"http":            "http://img.example/a.jpg",
	}
	for name, raw := range refused {
		t.Run("refused "+name, func(t *testing.T) {
			if got := core.SafeImageURL(raw); got != "" {
				t.Errorf("SafeImageURL(%q) = %q, want empty", raw, got)
			}
		})
	}
}

func TestNewProviderResult_KeepsHTTPSImageURLAndDoesNotLeakAcrossCalls(t *testing.T) {
	source := core.ProviderLink{Provider: core.ProviderDeezer, ExternalID: "1"}

	valid := core.NewProviderResult(core.ResultKindTrack, "T", "S", "https://img.example/a.jpg", source, core.Extras{})
	if valid.ImageURL != "https://img.example/a.jpg" {
		t.Errorf("ImageURL = %q, want the https URL unchanged", valid.ImageURL)
	}

	unsafe := core.NewProviderResult(core.ResultKindTrack, "T", "S", "http://img.example/a.jpg", source, core.Extras{})
	if unsafe.ImageURL != "" {
		t.Errorf("ImageURL = %q, want empty after an earlier valid call", unsafe.ImageURL)
	}
}

func TestExtras_WithResultCarriesAKnownNotExplicit(t *testing.T) {
	tests := []struct {
		name     string
		explicit *bool
		want     *bool
	}{
		{"known not explicit", core.BoolPtr(false), core.BoolPtr(false)},
		{"known explicit", core.BoolPtr(true), core.BoolPtr(true)},
		{"unknown", nil, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			extras := core.Extras{}.WithResult(memory.NewResult(0, "", memory.WithExplicit(tt.explicit)))

			if !reflect.DeepEqual(extras.Explicit, tt.want) {
				t.Errorf("explicit = %v, want %v", extras.Explicit, tt.want)
			}
		})
	}
}

func TestExtras_WithResultLeavesTheOriginalUntouched(t *testing.T) {
	original := core.Extras{Genre: "rap"}

	changed := original.WithResult(memory.NewResult(0, "", memory.WithISRCCode("GBARL1600460")))

	if original.ISRC != "" {
		t.Errorf("original ISRC = %q, want it untouched", original.ISRC)
	}
	if changed.ISRC != "GBARL1600460" || changed.Genre != "rap" {
		t.Errorf("copy = %+v, want the ISRC added and the genre kept", changed)
	}
}

func TestExtras_OrKeepsTheReceiversValuesAndFillsTheRest(t *testing.T) {
	canonical := core.Extras{Genre: "rap"}
	other := core.Extras{Genre: "pop", Album: "DAMN.", TopPick: true}

	got := canonical.Or(other)

	want := core.Extras{Genre: "rap", Album: "DAMN.", TopPick: true}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Or = %+v, want %+v", got, want)
	}
}

var identityFields = map[string]string{
	"Title":            "the recording's title",
	"Subtitle":         "the credited artist of a track",
	"Album":            "which release it sits on",
	"Year":             "release year tells reissues apart",
	"ReleaseDate":      "release date tells reissues apart",
	"RecordType":       "single, album or compilation",
	"ISRC":             "the recording code",
	"RecordingMBID":    "the recording id",
	"ReleaseMBID":      "the release id",
	"ReleaseGroupMBID": "the release group id",
	"ArtistMBID":       "the artist id",
	"UPC":              "the release barcode",
	"DeezerAlbumID":    "the provider's release id",
	"TrackPosition":    "disc and track on the release",
	"TrackCount":       "size of the release",
	"Contributors":     "credited artists and featured artists",
	"Explicit":         "explicit or clean version",
	"Duration":         "the recording's length",
	"Sources":          "where the audio can be fetched",
	"Xref":             "ids of the same entity in other catalogs",
}

var notIdentityFields = map[string]string{
	"Kind":           "selects which results qualify; the identity describes a track",
	"ImageURL":       "artwork, not identity",
	"ArtworkSource":  "artwork provenance, not identity",
	"ArtworkPath":    "artwork provenance, not identity",
	"Confidence":     "ranking signal, not identity",
	"Popularity":     "ranking signal, not identity",
	"ProviderRank":   "ranking signal, not identity",
	"FanCount":       "ranking signal, not identity",
	"Signature":      "dedupe key derived from the fields above",
	"ResolutionTier": "pipeline provenance, not identity",
	"Extras":         "provider-specific bag, not identity",
	"OtherISRCs":     "the stored codes besides ISRC, a lookup aid for the same-item decision",
	"OtherUPCs":      "the stored codes besides UPC, a lookup aid for the same-item decision",
}

func TestSearchResult_EveryFieldIsClassifiedAsIdentityOrNot(t *testing.T) {
	typ := reflect.TypeFor[core.SearchResult]()
	for i := range typ.NumField() {
		name := typ.Field(i).Name
		_, identity := identityFields[name]
		_, other := notIdentityFields[name]
		if identity == other {
			t.Errorf("SearchResult.%s must be listed in exactly one of identityFields and notIdentityFields", name)
		}
	}
	for name := range identityFields {
		if _, ok := typ.FieldByName(name); !ok {
			t.Errorf("identityFields lists %s, which SearchResult no longer has", name)
		}
	}
	for name := range notIdentityFields {
		if _, ok := typ.FieldByName(name); !ok {
			t.Errorf("notIdentityFields lists %s, which SearchResult no longer has", name)
		}
	}
}

func TestSearchResult_RecordingIdentityCarriesEveryIdentityFieldAndNoOther(t *testing.T) {
	full := filled[core.SearchResult]()
	want := full.RecordingIdentity()
	for name := range identityFields {
		if reflect.DeepEqual(withFieldCleared(full, name).RecordingIdentity(), want) {
			t.Errorf("clearing SearchResult.%s left the recording identity unchanged, want it carried", name)
		}
	}
	for name := range notIdentityFields {
		if !reflect.DeepEqual(withFieldCleared(full, name).RecordingIdentity(), want) {
			t.Errorf("clearing SearchResult.%s changed the recording identity, want it left out", name)
		}
	}
}

func TestSearchResult_RecordingIdentityFillsEveryIdentityField(t *testing.T) {
	got := reflect.ValueOf(filled[core.SearchResult]().RecordingIdentity())
	for i := range got.NumField() {
		if got.Field(i).IsZero() {
			t.Errorf("RecordingIdentity.%s stays empty for a fully populated result, want a field that search fills", got.Type().Field(i).Name)
		}
	}
}

func TestSearchResult_RecordingIdentityDoesNotShareItsExplicitFlagWithTheResult(t *testing.T) {
	flag := true
	result := memory.NewResult(core.ResultKindTrack, "Song", memory.WithExplicit(&flag))

	identity := result.RecordingIdentity()
	*identity.Explicit = false

	if !flag {
		t.Error("changing the identity's explicit flag changed the search result, want a copy")
	}
}

func TestSearchResult_RecordingIdentityOfABareResultIsTheZeroValue(t *testing.T) {
	identity := core.SearchResult{}.RecordingIdentity()

	if !reflect.DeepEqual(identity, music.RecordingIdentity{}) {
		t.Errorf("identity of an empty result = %+v, want the zero value", identity)
	}
}

func withFieldCleared(r core.SearchResult, name string) core.SearchResult {
	v := reflect.ValueOf(&r).Elem()
	field := v.FieldByName(name)
	field.Set(reflect.Zero(field.Type()))
	return r
}

func filled[T any]() T {
	var value T
	fill(reflect.ValueOf(&value).Elem(), "v", map[reflect.Type]bool{})
	return value
}

func fill(v reflect.Value, name string, filling map[reflect.Type]bool) {
	if v.Type() == reflect.TypeFor[music.TrackLength]() {
		v.Set(reflect.ValueOf(music.KnownTrackLength(1.5)))
		return
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString(name)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(1)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1.5)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		fill(v.Elem(), name, filling)
	case reflect.Slice:
		if filling[v.Type().Elem()] {
			return
		}
		filling[v.Type().Elem()] = true
		defer delete(filling, v.Type().Elem())
		v.Set(reflect.MakeSlice(v.Type(), 1, 1))
		fill(v.Index(0), name, filling)
	case reflect.Map:
		v.Set(reflect.MakeMap(v.Type()))
		key := reflect.New(v.Type().Key()).Elem()
		fill(key, name, filling)
		elem := reflect.New(v.Type().Elem()).Elem()
		fill(elem, name, filling)
		v.SetMapIndex(key, elem)
	case reflect.Interface:
		v.Set(reflect.ValueOf(name))
	case reflect.Struct:
		for i := range v.NumField() {
			fill(v.Field(i), v.Type().Field(i).Name, filling)
		}
	case reflect.Invalid, reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr,
		reflect.Complex64, reflect.Complex128, reflect.Array, reflect.Chan, reflect.Func, reflect.UnsafePointer:
		panic("fill: unsupported kind " + v.Kind().String())
	}
}
