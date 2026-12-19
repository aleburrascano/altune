package previewcheck

import (
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"context"
	"fmt"
)

const DefaultMatchMaxBitErrorRate = 0.18

type Matcher struct {
	previews *Previews
	printer  RawFingerprint
	matchMax float64
}

var _ ports.PreviewMatcher = (*Matcher)(nil)

func NewMatcher(previews *Previews, printer RawFingerprint, matchMax float64) *Matcher {
	return &Matcher{previews: previews, printer: printer, matchMax: matchMax}
}

func (m *Matcher) MatchesPreview(ctx context.Context, filePath string, target core.PreviewTarget) (core.PreviewComparison, error) {
	clip, err := m.previews.Clip(ctx, Target{ISRC: target.ISRC, DeezerTrackID: string(target.DeezerTrackID)})
	if err != nil {
		return core.PreviewComparison{}, err
	}
	if clip.Unavailable != "" {
		return core.PreviewComparison{Unavailable: clip.Unavailable}, nil
	}
	filePrint, err := m.printer.Print(ctx, filePath)
	if err != nil {
		return core.PreviewComparison{}, fmt.Errorf("fingerprint the file: %w", err)
	}
	if reason := NotComparable(filePrint, clip.Print); reason != "" {
		return core.PreviewComparison{Unavailable: reason}, nil
	}
	aligned, err := BestOffset(filePrint, clip.Print)
	if err != nil {
		return core.PreviewComparison{}, err
	}
	return core.PreviewComparison{
		Matched:        aligned.BitErrorRate <= m.matchMax,
		BitErrorRate:   aligned.BitErrorRate,
		OverlapSeconds: OverlapSeconds(len(clip.Print)),
	}, nil
}
