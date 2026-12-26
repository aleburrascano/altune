package apierror_test

import (
	"altune/api/shared/apierror"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"
)

func declaredCodeNames(d ast.Decl) []string {
	gd, ok := d.(*ast.GenDecl)
	if !ok || gd.Tok != token.VAR {
		return nil
	}
	var names []string
	for _, spec := range gd.Specs {
		for _, id := range spec.(*ast.ValueSpec).Names {
			if strings.HasPrefix(id.Name, "Code") {
				names = append(names, id.Name)
			}
		}
	}
	return names
}

func TestCatalog_ListsEveryDeclaredCode(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "codes.generated.go", nil, 0)
	if err != nil {
		t.Fatalf("parse codes.generated.go: %v", err)
	}
	declared := map[string]bool{}
	for _, decl := range f.Decls {
		for _, n := range declaredCodeNames(decl) {
			declared[n] = true
		}
	}
	if len(declared) == 0 {
		t.Fatal("found no declared codes; the guard would pass vacuously")
	}
	if got := len(apierror.Catalog()); got != len(declared) {
		t.Errorf("Catalog lists %d codes but codes.generated.go declares %d", got, len(declared))
	}
}

type catalogEntry struct {
	name string
	kind apierror.Kind
}

func TestCatalog_ListsEveryCodeTheAPICanAnswerWith(t *testing.T) {
	want := []catalogEntry{
		{"internal", apierror.KindInternal},
		{"request.invalid_id", apierror.KindInvalid},
		{"request.invalid_body", apierror.KindInvalid},
		{"request.too_large", apierror.KindTooLarge},
		{"request.timeout", apierror.KindTimeout},
		{"service.unavailable", apierror.KindUnavailable},
		{"auth.throttled", apierror.KindRateLimited},
		{"auth.unavailable", apierror.KindUnavailable},
		{"auth.token_invalid", apierror.KindUnauthenticated},
		{"auth.token_missing", apierror.KindUnauthenticated},
		{"auth.token_malformed", apierror.KindUnauthenticated},
		{"auth.token_signature_invalid", apierror.KindUnauthenticated},
		{"auth.token_expired", apierror.KindUnauthenticated},
		{"auth.token_revoked", apierror.KindUnauthenticated},
		{"auth.token_claim_missing_exp", apierror.KindUnauthenticated},
		{"auth.token_claim_invalid_iss", apierror.KindUnauthenticated},
		{"auth.token_claim_invalid_aud", apierror.KindUnauthenticated},
		{"auth.token_claim_invalid_sub", apierror.KindUnauthenticated},
		{"auth.token_claim_invalid_iat", apierror.KindUnauthenticated},
		{"auth_failure.invalid_body", apierror.KindInvalid},
		{"eventstream.streaming_unsupported", apierror.KindInternal},
		{"eventstream.too_many_streams", apierror.KindRateLimited},
		{"observe.principal_required", apierror.KindForbidden},
		{"observe.invalid_group_by", apierror.KindInvalid},
		{"observe.invalid_window_days", apierror.KindInvalid},
		{"observe.discography_quality_timeout", apierror.KindTimeout},
		{"observe.event_feed_unavailable", apierror.KindUnavailable},
		{"observe.stream_subscriber_limit", apierror.KindRateLimited},
		{"observe.streaming_unsupported", apierror.KindInternal},
		{"observe.stream_unavailable", apierror.KindUnavailable},
		{"catalog.track_not_found", apierror.KindNotFound},
		{"catalog.playlist_not_found", apierror.KindNotFound},
		{"catalog.audio_not_available", apierror.KindNotFound},
		{"catalog.audio_temporarily_unavailable", apierror.KindUnavailable},
		{"catalog.temporarily_unavailable", apierror.KindUnavailable},
		{"catalog.audio_orphaned", apierror.KindInternal},
		{"catalog.track_already_in_playlist", apierror.KindConflict},
		{"catalog.track_ids_required", apierror.KindInvalid},
		{"catalog.batch_too_large", apierror.KindInvalid},
		{"catalog.invalid_track_id", apierror.KindInvalid},
		{"catalog.featured_artist_key_required", apierror.KindInvalid},
		{"catalog.invalid_deezer_id", apierror.KindInvalid},
		{"catalog.playlist_full", apierror.KindInvalid},
		{"catalog.too_many_playlists", apierror.KindInvalid},
		{"catalog.library_full", apierror.KindInvalid},
		{"catalog.backfill_cooling_down", apierror.KindRateLimited},
		{"catalog.backfill_in_progress", apierror.KindConflict},
		{"catalog.audio_rate_limited", apierror.KindRateLimited},
		{"catalog.write_rate_limited", apierror.KindRateLimited},
		{"catalog.validation_error", apierror.KindInvalid},
		{"discovery.rate_limited", apierror.KindRateLimited},
		{"discovery.invalid_favorite", apierror.KindInvalid},
		{"discovery.favorites_full", apierror.KindConflict},
		{"discovery.invalid_event", apierror.KindInvalid},
		{"discovery.invalid_body", apierror.KindInvalid},
		{"discovery.invalid_event_type", apierror.KindInvalid},
		{"discovery.invalid_kind", apierror.KindInvalid},
		{"discovery.invalid_param", apierror.KindInvalid},
		{"discovery.invalid_provider", apierror.KindInvalid},
		{"discovery.q_required", apierror.KindInvalid},
		{"discovery.all_providers_failed", apierror.KindUnavailable},
		{"discovery.content_unserved", apierror.KindNotFound},
		{"discovery.provider_timeout", apierror.KindTimeout},
		{"discovery.provider_rate_limited", apierror.KindUnavailable},
		{"discovery.provider_circuit_open", apierror.KindUnavailable},
		{"enrichment_unavailable", apierror.KindUnavailable},
		{"discovery.provider_error", apierror.KindUpstreamFailed},
		{"playback.rate_limited", apierror.KindRateLimited},
		{"playback.unavailable", apierror.KindUnavailable},
		{"playback.stale_queue_write", apierror.KindConflict},
		{"playback.queue_position_mismatch", apierror.KindConflict},
		{"playback.position_ms_negative", apierror.KindInvalid},
		{"playback.queue_too_long", apierror.KindInvalid},
		{"playback.string_too_long", apierror.KindInvalid},
		{"playback.string_contains_nul", apierror.KindInvalid},
		{"playback.current_idx_out_of_range", apierror.KindInvalid},
		{"playback.current_track_id_missing", apierror.KindInvalid},
		{"playback.unknown_repeat_mode", apierror.KindInvalid},
		{"playback.unknown_source_kind", apierror.KindInvalid},
		{"playback.unrecognized_source_id", apierror.KindInvalid},
		{"playback.malformed_track_id", apierror.KindInvalid},
		{"playback.natural_order_mismatch", apierror.KindInvalid},
		{"playback.invalid_lyrics_query", apierror.KindInvalid},
		{"playback.lyrics_rate_limited", apierror.KindRateLimited},
		{"acquisition.retry_not_failed", apierror.KindConflict},
		{"acquisition.cooldown_active", apierror.KindRateLimited},
		{"acquisition.reacquire_not_ready", apierror.KindConflict},
		{"acquisition.job_in_flight", apierror.KindConflict},
		{"acquisition.shutting_down", apierror.KindUnavailable},
		{"acquisition.paused", apierror.KindUnavailable},
		{"acquisition.rate_limited", apierror.KindRateLimited},
	}

	got := apierror.Catalog()

	if len(got) != len(want) {
		t.Fatalf("catalog has %d codes, want %d: a code was added or removed without updating this list", len(got), len(want))
	}
	for i, w := range want {
		if got[i].String() != w.name || got[i].Kind() != w.kind {
			t.Errorf("catalog[%d] = %s (kind %s), want %s (kind %s)", i, got[i], got[i].Kind(), w.name, w.kind)
		}
		if got[i].Title() == "" {
			t.Errorf("catalog[%d] %s has no title", i, got[i])
		}
	}
}

func TestCatalog_NamesAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range apierror.Catalog() {
		for _, name := range c.Spellings() {
			if seen[name] {
				t.Errorf("spelling %s is in the catalog twice", name)
			}
			seen[name] = true
		}
	}
}

func TestCode_InCurrentSpellingTakesTheOwningModulesName(t *testing.T) {
	tests := []struct {
		code        apierror.Code
		legacy, new string
	}{
		{apierror.CodeDiscoveryRateLimited, "discovery.rate_limited", "search.rate_limited"},
		{apierror.CodeDiscoveryQueryRequired, "discovery.q_required", "search.q_required"},
		{apierror.CodeCatalogTrackNotFound, "catalog.track_not_found", "library.track_not_found"},
		{apierror.CodeAcquisitionPaused, "acquisition.paused", "download.paused"},
		{apierror.CodeRequestInvalid, "request.invalid_body", "request.invalid_body"},
		{apierror.CodeEnrichmentUnavailable, "enrichment_unavailable", "enrichment_unavailable"},
		{apierror.CodeObserveInvalidGroupBy, "observe.invalid_group_by", "observe.invalid_group_by"},
	}
	for _, tc := range tests {
		if got := tc.code.In(apierror.SpellingLegacy); got != tc.legacy {
			t.Errorf("%s in legacy spelling = %q, want %q", tc.code, got, tc.legacy)
		}
		if got := tc.code.In(apierror.SpellingCurrent); got != tc.new {
			t.Errorf("%s in current spelling = %q, want %q", tc.code, got, tc.new)
		}
	}
}

func TestCatalog_NoCodeStillCarriesAnOldModulePrefixInItsCurrentSpelling(t *testing.T) {
	for _, c := range apierror.Catalog() {
		current := c.In(apierror.SpellingCurrent)
		for _, old := range []string{"discovery.", "catalog.", "acquisition."} {
			if strings.HasPrefix(current, old) {
				t.Errorf("%s has no current spelling: it still says %s", c, current)
			}
		}
	}
}

func TestCode_SpellingsListsLegacyFirstAndOnlyOnceWhenNotRenamed(t *testing.T) {
	if got := strings.Join(apierror.CodeDiscoveryRateLimited.Spellings(), ","); got != "discovery.rate_limited,search.rate_limited" {
		t.Errorf("Spellings() = %q", got)
	}
	if got := apierror.CodeInternal.Spellings(); len(got) != 1 || got[0] != "internal" {
		t.Errorf("Spellings() of an unrenamed code = %v, want [internal]", got)
	}
}

func TestCatalog_ReturnsACopyCallersCannotEdit(t *testing.T) {
	first := apierror.Catalog()
	first[0] = apierror.CodeAuthThrottled

	if got := apierror.Catalog()[0]; got != apierror.CodeInternal {
		t.Errorf("catalog[0] = %s after a caller edited its copy, want internal", got)
	}
}
