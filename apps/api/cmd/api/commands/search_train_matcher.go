package commands

import (
	"altune/api/cmd/api/commands/matchertrain"
	"errors"
	"fmt"
	"io"
)

var errTrainFlags = errors.New("search-train-matcher: -search, -discography, -out, -min-at-one, -min-found and -min-mrr are required")

func RunSearchTrainMatcher(req matchertrain.Request, report io.Writer) error {
	f := req.Options.Floors
	if req.SearchPath == "" || req.DiscographyPath == "" || req.OutPath == "" || f.AtOne <= 0 || f.Found <= 0 || f.MRR <= 0 {
		return errTrainFlags
	}
	if err := matchertrain.Run(req, report); err != nil {
		return fmt.Errorf("search-train-matcher: %w", err)
	}
	return nil
}
