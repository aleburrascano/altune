package votesmodel

import (
	"altune/api/search/internal/domain"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

const FormatVersion = 1

var errVersion = errors.New("ranking votes: unsupported version")

type Row struct {
	Name  string  `json:"name"`
	AtOne int     `json:"at_one"`
	Found int     `json:"found"`
	MRR   float64 `json:"mrr"`
}

type HeldOut struct {
	Source            string    `json:"metrics_source"`
	Folds             int       `json:"folds"`
	Lambda            float64   `json:"lambda"`
	DropProbability   float64   `json:"drop_probability"`
	RefusalWeight     float64   `json:"refusal_weight,omitempty"`
	Taps              int       `json:"taps"`
	AtOne             int       `json:"at_one"`
	Found             int       `json:"found"`
	MRR               float64   `json:"mrr"`
	OracleDuplicates  int       `json:"search_oracle_duplicates_top10"`
	FalseMergeQueries int       `json:"false_merge_queries"`
	WithoutProvider   []Row     `json:"without_provider"`
	FoldLambdas       []float64 `json:"fold_lambdas"`
	FoldDrops         []float64 `json:"fold_drop_probabilities"`
}

const CrossValidated = "cross_validated"

type Gate struct {
	BootstrapDraws int     `json:"bootstrap_draws"`
	IntervalLevel  float64 `json:"interval_level"`
}

type Document struct {
	Version          int       `json:"version"`
	Features         []string  `json:"features"`
	Weights          []float64 `json:"weights"`
	TrainingDataHash string    `json:"training_data_hash"`
	TrainedThrough   time.Time `json:"trained_through,omitzero"`
	HeldOut          HeldOut   `json:"held_out"`
	Gate             Gate      `json:"gate"`
}

func Parse(raw []byte) (Document, domain.Votes, error) {
	var doc Document
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&doc); err != nil {
		return Document{}, domain.Votes{}, fmt.Errorf("parse the ranking votes: %w", err)
	}
	if doc.Version != FormatVersion {
		return Document{}, domain.Votes{}, fmt.Errorf("%w: got %d, want %d", errVersion, doc.Version, FormatVersion)
	}
	votes, err := domain.NewVotes(doc.Features, doc.Weights)
	if err != nil {
		return Document{}, domain.Votes{}, fmt.Errorf("build the ranking votes: %w", err)
	}
	return doc, votes, nil
}

func Encode(doc Document) ([]byte, error) {
	doc.Version = FormatVersion
	doc.Features = domain.VoteFeatureNames()
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("encode the ranking votes: %w", err)
	}
	return append(out, '\n'), nil
}
