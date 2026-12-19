package downloadtest_test

import (
	"altune/api/download/downloadtest"
	"altune/api/download/internal/contracttest"
	"altune/api/download/internal/core"
	"altune/api/download/internal/ports"
	"testing"
)

func TestFakeSources_KeepTheAudioSourceContractTheRealSourcesKeep(t *testing.T) {
	found := []core.AudioCandidate{downloadtest.Candidate("https://www.youtube.com/watch?v=fakeAAAAAAA", downloadtest.WithTitle("Blinding Lights"))}
	sources := map[string]ports.AudioSource{
		"answering": &downloadtest.AnsweringSource{Source: "answering", Found: found},
		"fresh":     downloadtest.FreshAudioSource{},
		"searcher":  &downloadtest.FakeAudioSearcher{Results: found},
		"per url":   downloadtest.PerURLSource{Found: found},
	}
	for name, source := range sources {
		t.Run(name, func(t *testing.T) {
			contracttest.AudioSourceContract(t, source, core.FindRequest{Title: "Blinding Lights", Artist: "The Weeknd"})
		})
	}
}
