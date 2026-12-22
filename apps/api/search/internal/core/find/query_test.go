package find_test

import (
	"altune/api/search/internal/core/find"
	"errors"
	"strings"
	"testing"
)

func TestNewQuery_AQueryOfOnlySpacesHasNoWords(t *testing.T) {
	_, err := find.NewQuery("   ")

	if !errors.Is(err, find.ErrEmptyQuery) {
		t.Errorf("NewQuery(spaces) error = %v, want ErrEmptyQuery", err)
	}
}

func TestNewQuery_AQueryOfTwoHundredAndOneCharactersIsTooLong(t *testing.T) {
	_, err := find.NewQuery(strings.Repeat("a", 201))

	if !errors.Is(err, find.ErrQueryTooLong) {
		t.Errorf("NewQuery(201 characters) error = %v, want ErrQueryTooLong", err)
	}
}

func TestNewQuery_AQueryOfThirtyThreeWordsIsTooLong(t *testing.T) {
	_, err := find.NewQuery(strings.TrimSpace(strings.Repeat("a ", 33)))

	if !errors.Is(err, find.ErrQueryTooLong) {
		t.Errorf("NewQuery(33 words) error = %v, want ErrQueryTooLong", err)
	}
}

func TestNewQuery_KeepsTheTypedTextWithoutTheSpacesAround(t *testing.T) {
	query, err := find.NewQuery("  Halo Beyoncé ")
	if err != nil {
		t.Fatalf("NewQuery: %v", err)
	}
	if query.Text() != "Halo Beyoncé" {
		t.Errorf("Text() = %q, want %q", query.Text(), "Halo Beyoncé")
	}
}
