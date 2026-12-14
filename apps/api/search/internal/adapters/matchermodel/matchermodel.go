package matchermodel

import (
	"altune/api/search/internal/domain"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
)

const FormatVersion = 1

var errVersion = errors.New("same-item model: unsupported version")

type HeldOut struct {
	Folds          int     `json:"folds"`
	Lambda         float64 `json:"lambda"`
	Positives      int     `json:"positives"`
	Negatives      int     `json:"negatives"`
	LogLoss        float64 `json:"log_loss"`
	AUC            float64 `json:"auc"`
	SearchAtOne    int     `json:"search_at_one"`
	SearchFound    int     `json:"search_found"`
	SearchMRR      float64 `json:"search_mrr"`
	SearchDupTop10 int     `json:"search_oracle_duplicates_top10"`
	SplitPairs     int     `json:"discography_split_pairs"`
	FalseMerges    int     `json:"false_merges"`
}

type Floors struct {
	AtOne              int      `json:"search_at_one"`
	Found              int      `json:"search_found"`
	MRR                float64  `json:"search_mrr"`
	SearchDupTop10     int      `json:"search_oracle_duplicates_top10"`
	SplitPairs         int      `json:"discography_split_pairs"`
	FalseMerges        int      `json:"false_merges"`
	AcceptedRegression []string `json:"accepted_regression,omitempty"`
}

type Document struct {
	Version          int       `json:"version"`
	Features         []string  `json:"features"`
	Weights          []float64 `json:"weights"`
	Means            []float64 `json:"means"`
	Scales           []float64 `json:"scales"`
	Bias             float64   `json:"bias"`
	Cutoff           float64   `json:"cutoff"`
	TrainingDataHash string    `json:"training_data_hash"`
	HeldOut          HeldOut   `json:"held_out"`
	Floors           Floors    `json:"floors"`
}

func Parse(raw []byte) (Document, domain.Matcher, error) {
	var doc Document
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return Document{}, domain.Matcher{}, fmt.Errorf("parse the same-item model: %w", err)
	}
	if doc.Version != FormatVersion {
		return Document{}, domain.Matcher{}, fmt.Errorf("%w: got %d, want %d", errVersion, doc.Version, FormatVersion)
	}
	m, err := domain.NewMatcher(domain.MatcherParams{
		Features: doc.Features,
		Weights:  doc.Weights,
		Means:    doc.Means,
		Scales:   doc.Scales,
		Bias:     doc.Bias,
		Cutoff:   doc.Cutoff,
	})
	if err != nil {
		return Document{}, domain.Matcher{}, fmt.Errorf("build the same-item model: %w", err)
	}
	return doc, m, nil
}

func Encode(doc Document) ([]byte, error) {
	doc.Version = FormatVersion
	doc.Features = domain.PairFeatureNames()
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode the same-item model: %w", err)
	}
	return append(out, '\n'), nil
}
