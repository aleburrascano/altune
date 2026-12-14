package domain

import "time"

type TrainingLabel string

const (
	TrainingLabelTap     TrainingLabel = "tap"
	TrainingLabelRefusal TrainingLabel = "refusal"
)

func (l TrainingLabel) Valid() bool {
	return l == TrainingLabelTap || l == TrainingLabelRefusal
}

type TrainingKey struct {
	SearchID  SearchID
	Signature string
	Label     TrainingLabel
}

type TrainingRecord struct {
	SearchID  SearchID
	Label     TrainingLabel
	Kind      string
	Signature string
	Position  int
	At        time.Time
	Group     string
	Providers [][]SearchResult
	Relevance Relevance
	Facts     map[string]ItemFacts
}

func (r TrainingRecord) Key() TrainingKey {
	return TrainingKey{SearchID: r.SearchID, Signature: r.Signature, Label: r.Label}
}

type ReleaseListing struct {
	Provider Provider
	Releases []SearchResult
}

type TrainingPage struct {
	Seed     string
	At       time.Time
	Partial  bool
	Listings []ReleaseListing
	Facts    map[string]ItemFacts
}
