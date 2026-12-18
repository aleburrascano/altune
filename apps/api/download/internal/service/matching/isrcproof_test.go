package matching_test

import (
	"altune/api/download/internal/domain"
	"altune/api/download/internal/service/matching"
	"altune/api/shared/music"
	"testing"
)

const (
	drinkingISRC  = "CAA509814003"
	drinkingAlbum = "5d6efd30-23c6-4a9b-85af-706ea2df9022"
	drinkingRemix = "d3dc2825-20c0-4a4f-a963-baa589049146"
)

func albumIdentity() domain.ResolvedRecording {
	return domain.ResolvedRecording{ISRC: drinkingISRC, MBID: drinkingAlbum, MBIDs: []domain.MBID{drinkingAlbum}}
}

func survivingAlbum() []domain.LinkedRecording {
	return []domain.LinkedRecording{{MBID: drinkingAlbum, Duration: music.KnownTrackLength(236)}}
}

func doubted(identity domain.ResolvedRecording) domain.ResolvedRecording {
	identity.ReferenceDoubted = true
	return identity
}

func TestProve(t *testing.T) {
	tests := []struct {
		name       string
		facts      matching.ProofFacts
		wantISRC   string
		wantSource domain.ProofSource
	}{
		{
			name:       "the catalog's own ISRC is never replaced by a proven one",
			facts:      matching.ProofFacts{CatalogISRC: "USWB19901214", Identity: domain.ResolvedRecording{ISRC: "DEUM71724939", MBID: drinkingAlbum, MBIDs: []domain.MBID{drinkingAlbum}}, HardVerdict: true, Surviving: survivingAlbum()},
			wantISRC:   "USWB19901214",
			wantSource: domain.ProofCatalog,
		},
		{
			name:       "the catalog's own ISRC stands with nothing else known",
			facts:      matching.ProofFacts{CatalogISRC: "USWB19901214"},
			wantISRC:   "USWB19901214",
			wantSource: domain.ProofCatalog,
		},
		{
			name:       "the pinned recording's ISRC",
			facts:      matching.ProofFacts{CatalogMBID: drinkingAlbum, Identity: albumIdentity()},
			wantISRC:   drinkingISRC,
			wantSource: domain.ProofPinnedRecording,
		},
		{
			name:       "a fingerprint that hard-matches the identity's recording proves its ISRC",
			facts:      matching.ProofFacts{Identity: albumIdentity(), HardVerdict: true, Surviving: survivingAlbum()},
			wantISRC:   drinkingISRC,
			wantSource: domain.ProofFingerprint,
		},
		{
			name:       "an identity ISRC with no proof is unproven",
			facts:      matching.ProofFacts{Identity: domain.ResolvedRecording{ISRC: drinkingISRC, MBID: drinkingRemix, MBIDs: []domain.MBID{drinkingRemix}}},
			wantSource: domain.ProofUnproven,
		},
		{
			name:       "a doubted reference does not prove its ISRC",
			facts:      matching.ProofFacts{Identity: doubted(albumIdentity()), HardVerdict: true, Surviving: survivingAlbum()},
			wantSource: domain.ProofUnproven,
		},
		{
			name:       "a hard verdict outside the reference set does not prove the ISRC",
			facts:      matching.ProofFacts{Identity: albumIdentity(), HardVerdict: true, Surviving: []domain.LinkedRecording{{MBID: "some-other-recording"}}},
			wantSource: domain.ProofUnproven,
		},
		{
			name:       "a soft verdict on the identity's recording does not prove the ISRC",
			facts:      matching.ProofFacts{Identity: albumIdentity(), Surviving: survivingAlbum()},
			wantSource: domain.ProofUnproven,
		},
		{
			name:       "a surviving recording with no MBID proves nothing",
			facts:      matching.ProofFacts{Identity: domain.ResolvedRecording{ISRC: drinkingISRC, MBIDs: []domain.MBID{""}}, HardVerdict: true, Surviving: []domain.LinkedRecording{{}}},
			wantSource: domain.ProofUnproven,
		},
		{
			name:       "an identity with no MBID is not the pin of a track with none",
			facts:      matching.ProofFacts{Identity: domain.ResolvedRecording{ISRC: drinkingISRC}},
			wantSource: domain.ProofUnproven,
		},
		{
			name:       "a pin on another recording proves nothing",
			facts:      matching.ProofFacts{CatalogMBID: drinkingRemix, Identity: albumIdentity()},
			wantSource: domain.ProofUnproven,
		},
		{
			name:       "no ISRC anywhere is unproven even when pinned and fingerprinted",
			facts:      matching.ProofFacts{CatalogMBID: drinkingAlbum, Identity: domain.ResolvedRecording{MBID: drinkingAlbum, MBIDs: []domain.MBID{drinkingAlbum}}, HardVerdict: true, Surviving: survivingAlbum()},
			wantSource: domain.ProofUnproven,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			isrc, source := matching.ProveISRC(tt.facts)
			if isrc != tt.wantISRC || source != tt.wantSource {
				t.Errorf("Prove = (%q, %q), want (%q, %q)", isrc, source, tt.wantISRC, tt.wantSource)
			}
		})
	}
}

func TestSource_NamesStoredInAcquisitionEvidenceStayStable(t *testing.T) {
	t.Parallel()
	stored := map[domain.ProofSource]string{
		domain.ProofCatalog:         "catalog",
		domain.ProofPinnedRecording: "pinned_recording",
		domain.ProofFingerprint:     "fingerprint",
		domain.ProofUnproven:        "unproven",
	}
	for source, want := range stored {
		if string(source) != want {
			t.Errorf("isrc_source %q, want %q: acquisition_evidence rows and the eval adapter read this name", source, want)
		}
	}
}
