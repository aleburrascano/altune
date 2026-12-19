package matching_test

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/shell/matching"
	"altune/api/shared/music"
	"testing"
)

const (
	drinkingISRC  = "CAA509814003"
	drinkingAlbum = "5d6efd30-23c6-4a9b-85af-706ea2df9022"
	drinkingRemix = "d3dc2825-20c0-4a4f-a963-baa589049146"
)

func albumIdentity() core.ResolvedRecording {
	return core.ResolvedRecording{ISRC: drinkingISRC, MBID: drinkingAlbum, MBIDs: []core.MBID{drinkingAlbum}}
}

func survivingAlbum() []core.LinkedRecording {
	return []core.LinkedRecording{{MBID: drinkingAlbum, Duration: music.KnownTrackLength(236)}}
}

func doubted(identity core.ResolvedRecording) core.ResolvedRecording {
	identity.ReferenceDoubted = true
	return identity
}

func TestProveISRC_OnlyACatalogAPinOrAHardFingerprintProvesIt(t *testing.T) {
	tests := []struct {
		name       string
		facts      matching.ProofFacts
		wantISRC   string
		wantSource core.ProofSource
	}{
		{
			name:       "the catalog's own ISRC is never replaced by a proven one",
			facts:      matching.ProofFacts{CatalogISRC: "USWB19901214", Identity: core.ResolvedRecording{ISRC: "DEUM71724939", MBID: drinkingAlbum, MBIDs: []core.MBID{drinkingAlbum}}, HardVerdict: true, Surviving: survivingAlbum()},
			wantISRC:   "USWB19901214",
			wantSource: core.ProofCatalog,
		},
		{
			name:       "the catalog's own ISRC stands with nothing else known",
			facts:      matching.ProofFacts{CatalogISRC: "USWB19901214"},
			wantISRC:   "USWB19901214",
			wantSource: core.ProofCatalog,
		},
		{
			name:       "the pinned recording's ISRC",
			facts:      matching.ProofFacts{CatalogMBID: drinkingAlbum, Identity: albumIdentity()},
			wantISRC:   drinkingISRC,
			wantSource: core.ProofPinnedRecording,
		},
		{
			name:       "a fingerprint that hard-matches the identity's recording proves its ISRC",
			facts:      matching.ProofFacts{Identity: albumIdentity(), HardVerdict: true, Surviving: survivingAlbum()},
			wantISRC:   drinkingISRC,
			wantSource: core.ProofFingerprint,
		},
		{
			name:       "an identity ISRC with no proof is unproven",
			facts:      matching.ProofFacts{Identity: core.ResolvedRecording{ISRC: drinkingISRC, MBID: drinkingRemix, MBIDs: []core.MBID{drinkingRemix}}},
			wantSource: core.ProofUnproven,
		},
		{
			name:       "a doubted reference does not prove its ISRC",
			facts:      matching.ProofFacts{Identity: doubted(albumIdentity()), HardVerdict: true, Surviving: survivingAlbum()},
			wantSource: core.ProofUnproven,
		},
		{
			name:       "a hard verdict outside the reference set does not prove the ISRC",
			facts:      matching.ProofFacts{Identity: albumIdentity(), HardVerdict: true, Surviving: []core.LinkedRecording{{MBID: "some-other-recording"}}},
			wantSource: core.ProofUnproven,
		},
		{
			name:       "a soft verdict on the identity's recording does not prove the ISRC",
			facts:      matching.ProofFacts{Identity: albumIdentity(), Surviving: survivingAlbum()},
			wantSource: core.ProofUnproven,
		},
		{
			name:       "a surviving recording with no MBID proves nothing",
			facts:      matching.ProofFacts{Identity: core.ResolvedRecording{ISRC: drinkingISRC, MBIDs: []core.MBID{""}}, HardVerdict: true, Surviving: []core.LinkedRecording{{}}},
			wantSource: core.ProofUnproven,
		},
		{
			name:       "an identity with no MBID is not the pin of a track with none",
			facts:      matching.ProofFacts{Identity: core.ResolvedRecording{ISRC: drinkingISRC}},
			wantSource: core.ProofUnproven,
		},
		{
			name:       "a pin on another recording proves nothing",
			facts:      matching.ProofFacts{CatalogMBID: drinkingRemix, Identity: albumIdentity()},
			wantSource: core.ProofUnproven,
		},
		{
			name:       "no ISRC anywhere is unproven even when pinned and fingerprinted",
			facts:      matching.ProofFacts{CatalogMBID: drinkingAlbum, Identity: core.ResolvedRecording{MBID: drinkingAlbum, MBIDs: []core.MBID{drinkingAlbum}}, HardVerdict: true, Surviving: survivingAlbum()},
			wantSource: core.ProofUnproven,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			isrc, source := matching.ProveISRC(tt.facts)
			if string(isrc) != tt.wantISRC || source != tt.wantSource {
				t.Errorf("Prove = (%q, %q), want (%q, %q)", isrc, source, tt.wantISRC, tt.wantSource)
			}
		})
	}
}

func TestSource_NamesStoredInAcquisitionEvidenceStayStable(t *testing.T) {
	t.Parallel()
	stored := map[core.ProofSource]string{
		core.ProofCatalog:         "catalog",
		core.ProofPinnedRecording: "pinned_recording",
		core.ProofFingerprint:     "fingerprint",
		core.ProofUnproven:        "unproven",
	}
	for source, want := range stored {
		if string(source) != want {
			t.Errorf("isrc_source %q, want %q: acquisition_evidence rows and the eval adapter read this name", source, want)
		}
	}
}
