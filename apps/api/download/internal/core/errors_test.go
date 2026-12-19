package core_test

import (
	"altune/api/download/internal/core"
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
	kind, ok := core.KindOf(fmt.Errorf("claim job: %w", core.ErrLeaseLost))

	if !ok || kind != core.KindConflict {
		t.Errorf("KindOf(wrapped ErrLeaseLost) = %v, %v, want conflict", kind, ok)
	}
}

func TestKindOf_AnErrorWithNoKindHasNone(t *testing.T) {
	if kind, ok := core.KindOf(errors.New("disk on fire")); ok {
		t.Errorf("KindOf(plain error) = %v, true, want no kind", kind)
	}
}

func TestKindedError_EachSentinelMatchesOnlyItself(t *testing.T) {
	if errors.Is(core.ErrRetryNotFailed, core.ErrReacquireNotReady) {
		t.Error("ErrRetryNotFailed matches ErrReacquireNotReady, want each sentinel to match only itself")
	}
}

type kindedCase struct {
	err  error
	kind core.ErrorKind
}

func everyDomainError() map[string]kindedCase {
	return map[string]kindedCase{
		"ErrRetryNotFailed":      {core.ErrRetryNotFailed, core.KindConflict},
		"ErrCooldownActive":      {core.ErrCooldownActive, core.KindRateLimited},
		"ErrReacquireNotReady":   {core.ErrReacquireNotReady, core.KindConflict},
		"ErrTrackJobInFlight":    {core.ErrTrackJobInFlight, core.KindConflict},
		"ErrSchedulerShutdown":   {core.ErrSchedulerShutdown, core.KindUnavailable},
		"ErrAcquisitionPaused":   {core.ErrAcquisitionPaused, core.KindUnavailable},
		"ErrLeaseLost":           {core.ErrLeaseLost, core.KindConflict},
		"ErrNoJobAvailable":      {core.ErrNoJobAvailable, core.KindNotFound},
		"ErrJobKindConflict":     {core.ErrJobKindConflict, core.KindConflict},
		"ErrSearchDegraded":      {core.ErrSearchDegraded, core.KindUnavailable},
		"ErrEmptyFingerprint":    {core.ErrEmptyFingerprint, core.KindInvalid},
		"ErrIdentifyThrottled":   {core.ErrIdentifyThrottled, core.KindUnavailable},
		"ErrStoreUnavailable":    {core.ErrStoreUnavailable, core.KindUnavailable},
		"ErrIllegalTransition":   {core.ErrIllegalTransition, core.KindConflict},
		"ErrTrackNotFound":       {core.ErrTrackNotFound, core.KindNotFound},
		"ErrTrackMissing":        {core.ErrTrackMissing, core.KindNotFound},
		"ErrRowRefused":          {core.ErrRowRefused, core.KindInvalid},
		"ErrNoAudioIdentifier":   {core.ErrNoAudioIdentifier, core.KindUnavailable},
		"ErrNoAudioProber":       {core.ErrNoAudioProber, core.KindUnavailable},
		"ErrNoStoredAudioReader": {core.ErrNoStoredAudioReader, core.KindUnavailable},
		"SourceUnavailableError": {&core.SourceUnavailableError{Source: "ytdlp", Err: errors.New("http error 429")}, core.KindUnavailable},
	}
}

func TestKindOf_EveryDomainErrorHasItsKind(t *testing.T) {
	for name, want := range everyDomainError() {
		if kind, ok := core.KindOf(fmt.Errorf("wrapped: %w", want.err)); !ok || kind != want.kind {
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

	if kind, ok := core.KindOf(err); !ok || kind != core.KindConflict {
		t.Errorf("KindOf(%v) = %v, %v, want conflict", err, kind, ok)
	}
}
