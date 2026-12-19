package core_test

import (
	"altune/api/library/internal/core"
	"altune/api/shared/music"
	"testing"
)

func TestFailureAliasesForwardToShared(t *testing.T) {
	reason := core.JoinFailureReason(core.FailureNoConfidentMatch, "none")
	if reason != "no_confident_match"+music.FailureDetailSeparator+"none" {
		t.Errorf("JoinFailureReason = %q", reason)
	}
	code, detail := core.SplitFailureReason(reason)
	if code != core.FailureNoConfidentMatch || detail != "none" {
		t.Errorf("SplitFailureReason = %q, %q", code, detail)
	}
	if !code.Known() {
		t.Error("Known = false")
	}
	if got := core.FailureMessage(&reason); got != "Couldn't find this track" {
		t.Errorf("FailureMessage = %q", got)
	}
}
