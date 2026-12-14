package learning_test

import (
	"altune/api/search"
	"altune/api/search/internal/adapters/capture"
	"altune/api/search/internal/domain"
	"altune/api/search/internal/learning"
	"fmt"
	"testing"
	"time"
)

type pairedQuery struct {
	word    string
	right   search.SearchResult
	wrong   search.SearchResult
	answers [][]search.SearchResult
}

func queryWhereDeezerLeadsWrong(t *testing.T, word string) pairedQuery {
	t.Helper()
	right := votesResult(t, word+" right", "artist z", "deezer", "d-right-"+word)
	wrong := votesResult(t, word+" wrong", "artist a", "deezer", "d-wrong-"+word)
	spotifyRight := votesResult(t, word+" right", "artist z", "spotify", "s-right-"+word)
	spotifyWrong := votesResult(t, word+" wrong", "artist a", "spotify", "s-wrong-"+word)
	return pairedQuery{
		word: word, right: right, wrong: wrong,
		answers: [][]search.SearchResult{{wrong, right}, {spotifyRight, spotifyWrong}},
	}
}

func (q pairedQuery) record(signature string, at time.Time) capture.Record {
	return capture.Record{
		Tap:       capture.Tap{QueryNorm: q.word, Kind: "track", Signature: signature, TappedAt: at},
		Providers: q.answers,
	}
}

type refusalWorld struct {
	taps     []capture.Record
	refusals []capture.Record
}

func worldOf(t *testing.T, taps, refused int, refuse func(q pairedQuery, i int) string) refusalWorld {
	t.Helper()
	w := refusalWorld{}
	at := refitBase
	for i := range taps {
		q := queryWhereDeezerLeadsWrong(t, fmt.Sprintf("split%d", i))
		w.taps = append(w.taps, q.record(domain.ResultSignature(q.right), at))
		at = at.Add(time.Minute)
	}
	for i := range refused {
		q := queryWhereDeezerLeadsWrong(t, fmt.Sprintf("refined%d", i))
		w.refusals = append(w.refusals, q.record(refuse(q, i), at))
		at = at.Add(time.Minute)
	}
	return w
}

func refuseWhatDeezerPutsFirst(q pairedQuery, _ int) string { return domain.ResultSignature(q.wrong) }

func refuseAtRandom(q pairedQuery, i int) string {
	if i%2 == 0 {
		return domain.ResultSignature(q.wrong)
	}
	return domain.ResultSignature(q.right)
}

func refusalOptions() learning.VotesOptions {
	opt := learning.DefaultVotesOptions()
	opt.Lambdas = []float64{0.01, 0.1}
	opt.Drops = []float64{0}
	return opt
}

func chosenWeight(t *testing.T, w refusalWorld) float64 {
	t.Helper()
	matcher, err := search.EmbeddedMatcher()
	if err != nil {
		t.Fatal(err)
	}
	weight, err := learning.ChosenRefusalWeight(w.taps, w.refusals, matcher, refusalOptions())
	if err != nil {
		t.Fatalf("choose: %v", err)
	}
	return weight
}

func TestRefusals_InformativeRefusalsAreGivenAWeightAboveZeroByCrossValidation(t *testing.T) {
	w := worldOf(t, 5, 40, refuseWhatDeezerPutsFirst)

	if got := chosenWeight(t, w); got <= 0 {
		t.Errorf("refusal weight = %v, want above 0: refusals of the result the first provider put on top teach which provider to trust", got)
	}
}

func TestRefusals_NoiseRefusalsGetWeightZero(t *testing.T) {
	w := worldOf(t, 5, 40, refuseAtRandom)

	if got := chosenWeight(t, w); got != 0 {
		t.Errorf("refusal weight = %v, want 0: refusals that name the right and the wrong result alike teach nothing", got)
	}
}

func TestRefusals_WithNoneThereIsNothingToChoose(t *testing.T) {
	w := worldOf(t, 5, 0, refuseAtRandom)

	if got := chosenWeight(t, w); got != 0 {
		t.Errorf("refusal weight = %v, want 0 with no refusals", got)
	}
}

func TestRefusals_ARefitRecordsTheChosenRefusalWeightInTheDocumentOnlyWhenRefusalsHelped(t *testing.T) {
	w := worldOf(t, 5, 40, refuseWhatDeezerPutsFirst)
	matcher, err := search.EmbeddedMatcher()
	if err != nil {
		t.Fatal(err)
	}
	live := learning.VotesLive{Matcher: matcher}

	with, err := learning.RefitVotes(w.taps, w.refusals, withCutoff(live, w.taps[2].TappedAt), domain.RecordingIndex{}, refusalOptions(), "hash")
	if err != nil {
		t.Fatalf("RefitVotes: %v", err)
	}
	without, err := learning.RefitVotes(w.taps, nil, withCutoff(live, w.taps[2].TappedAt), domain.RecordingIndex{}, refusalOptions(), "hash")
	if err != nil {
		t.Fatalf("RefitVotes without refusals: %v", err)
	}

	if with.Document.HeldOut.RefusalWeight <= 0 || without.Document.HeldOut.RefusalWeight != 0 {
		t.Errorf("refusal weights = %v with refusals and %v without, want a weight above 0 only with them", with.Document.HeldOut.RefusalWeight, without.Document.HeldOut.RefusalWeight)
	}
}

func withCutoff(live learning.VotesLive, cutoff time.Time) learning.VotesLive {
	live.Document.TrainedThrough = cutoff
	return live
}
