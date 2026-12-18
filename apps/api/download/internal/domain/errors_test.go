package domain_test

import (
	"altune/api/download/internal/domain"
	"altune/api/shared/music"
	"errors"
	"fmt"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestKindOf_FindsTheKindThroughAWrap(t *testing.T) {
	kind, ok := domain.KindOf(fmt.Errorf("claim job: %w", domain.ErrLeaseLost))

	if !ok || kind != domain.KindConflict {
		t.Errorf("KindOf(wrapped ErrLeaseLost) = %v, %v, want conflict", kind, ok)
	}
}

func TestKindOf_AnErrorWithNoKindHasNone(t *testing.T) {
	if kind, ok := domain.KindOf(errors.New("disk on fire")); ok {
		t.Errorf("KindOf(plain error) = %v, true, want no kind", kind)
	}
}

func TestKindedError_EachSentinelMatchesOnlyItself(t *testing.T) {
	if errors.Is(domain.ErrRetryNotFailed, domain.ErrReacquireNotReady) {
		t.Error("ErrRetryNotFailed matches ErrReacquireNotReady, want each sentinel to match only itself")
	}
}

type kindedCase struct {
	err  error
	kind domain.ErrorKind
}

func everyDomainError() map[string]kindedCase {
	return map[string]kindedCase{
		"ErrRetryNotFailed":      {domain.ErrRetryNotFailed, domain.KindConflict},
		"ErrCooldownActive":      {domain.ErrCooldownActive, domain.KindRateLimited},
		"ErrReacquireNotReady":   {domain.ErrReacquireNotReady, domain.KindConflict},
		"ErrTrackJobInFlight":    {domain.ErrTrackJobInFlight, domain.KindConflict},
		"ErrSchedulerShutdown":   {domain.ErrSchedulerShutdown, domain.KindUnavailable},
		"ErrAcquisitionPaused":   {domain.ErrAcquisitionPaused, domain.KindUnavailable},
		"ErrLeaseLost":           {domain.ErrLeaseLost, domain.KindConflict},
		"ErrNoJobAvailable":      {domain.ErrNoJobAvailable, domain.KindNotFound},
		"ErrJobKindConflict":     {domain.ErrJobKindConflict, domain.KindConflict},
		"ErrSearchDegraded":      {domain.ErrSearchDegraded, domain.KindUnavailable},
		"ErrEmptyFingerprint":    {domain.ErrEmptyFingerprint, domain.KindInvalid},
		"ErrIdentifyThrottled":   {domain.ErrIdentifyThrottled, domain.KindUnavailable},
		"ErrStoreUnavailable":    {domain.ErrStoreUnavailable, domain.KindUnavailable},
		"ErrIllegalTransition":   {domain.ErrIllegalTransition, domain.KindConflict},
		"ErrTrackNotFound":       {domain.ErrTrackNotFound, domain.KindNotFound},
		"ErrNoAudioIdentifier":   {domain.ErrNoAudioIdentifier, domain.KindUnavailable},
		"ErrNoAudioProber":       {domain.ErrNoAudioProber, domain.KindUnavailable},
		"ErrNoStoredAudioReader": {domain.ErrNoStoredAudioReader, domain.KindUnavailable},
		"SourceUnavailableError": {&domain.SourceUnavailableError{Source: "ytdlp", Err: errors.New("http error 429")}, domain.KindUnavailable},
	}
}

func TestKindOf_EveryDomainErrorHasItsKind(t *testing.T) {
	for name, want := range everyDomainError() {
		if kind, ok := domain.KindOf(fmt.Errorf("wrapped: %w", want.err)); !ok || kind != want.kind {
			t.Errorf("KindOf(%s) = %v, %v, want %v", name, kind, ok, want.kind)
		}
	}
}

func TestEveryDomainError_ListsEachErrorTheDomainExports(t *testing.T) {
	declared, listed := exportedErrors(t), slices.Sorted(maps.Keys(everyDomainError()))

	if !slices.Equal(declared, listed) {
		t.Errorf("the domain exports the errors %v, and the kinds are tested for %v", declared, listed)
	}
}

var errorName = regexp.MustCompile(`^(Err[A-Z]\w*|[A-Z]\w*Error)$`)

func exportedErrors(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("list the domain's files: %v", err)
	}
	var names []string
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), entry.Name(), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", entry.Name(), err)
		}
		for name := range file.Scope.Objects {
			if errorName.MatchString(name) && name != "KindedError" {
				names = append(names, name)
			}
		}
	}
	slices.Sort(names)
	return names
}

func TestKindOf_AnIllegalTransitionFromSharedMusicIsAConflict(t *testing.T) {
	_, err := music.Transition(music.AcquisitionPending, music.EventRevertToPending)

	if kind, ok := domain.KindOf(err); !ok || kind != domain.KindConflict {
		t.Errorf("KindOf(%v) = %v, %v, want conflict", err, kind, ok)
	}
}
