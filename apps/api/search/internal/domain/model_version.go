package domain

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"
)

type ModelKind string

const (
	ModelKindSameItem ModelKind = "sameitem"
	ModelKindVotes    ModelKind = "votes"
)

var (
	ErrModelKindUnknown = errors.New("model registry: unknown model kind")
	ErrModelNotFound    = errors.New("model registry: no such model version of that kind")
	ErrModelInvalid     = errors.New("model registry: a model needs a JSON object document, a training data hash, an author and a reason")
	ErrModelPinned      = errors.New("model registry: the kind is pinned by an operator; unpin it before publishing")
)

func ParseModelKind(raw string) (ModelKind, error) {
	switch kind := ModelKind(raw); kind {
	case ModelKindSameItem, ModelKindVotes:
		return kind, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrModelKindUnknown, raw)
	}
}

func (k ModelKind) Valid() bool {
	_, err := ParseModelKind(string(k))
	return err == nil
}

func ValidateModelPublication(kind ModelKind, document []byte, hash, createdBy, reason string) error {
	if !kind.Valid() {
		return fmt.Errorf("%w: %q", ErrModelKindUnknown, string(kind))
	}
	if !json.Valid(document) || document[0] != '{' || hash == "" || createdBy == "" || reason == "" {
		return ErrModelInvalid
	}
	return nil
}

type ModelID int64

func (id ModelID) String() string { return strconv.FormatInt(int64(id), 10) }

type ModelVersion struct {
	ID       ModelID
	Document []byte
	Pinned   bool
}

type ModelListing struct {
	ID               ModelID
	CreatedAt        time.Time
	CreatedBy        string
	Reason           string
	TrainingDataHash string
	Live             bool
	Pinned           bool
}

const MaxModelListing = 200

var ErrListingLimit = errors.New("model registry: a listing needs a limit from 1 to the registry maximum")

func ValidateListingLimit(limit int) error {
	if limit < 1 || limit > MaxModelListing {
		return fmt.Errorf("%w: got %d, maximum %d", ErrListingLimit, limit, MaxModelListing)
	}
	return nil
}
