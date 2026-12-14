package searchreplay

import (
	"altune/api/cmd/api/commands/jsonlines"
	"altune/api/search"
	"altune/api/shared/music"
	"errors"
	"fmt"
	"io"
)

type recordingLine struct {
	ISRC  string   `json:"isrc"`
	MBIDs []string `json:"mbids"`
}

func ReadRecordings(in io.Reader) (search.RecordingIndex, error) {
	lines, err := jsonlines.Read[recordingLine](in)
	if errors.Is(err, jsonlines.ErrEmpty) {
		return nil, errors.New("recordings: the input holds no lines")
	}
	if err != nil {
		return nil, fmt.Errorf("recordings: %w", err)
	}
	index := search.RecordingIndex{}
	for _, line := range lines {
		for _, mbid := range line.MBIDs {
			index.Add(line.ISRC, mbid)
		}
	}
	return index, nil
}

type FalseMerges struct {
	Checked  int
	Queries  int
	Merged   int
	Examples []Duplicate
}

func (f *FalseMerges) observe(queryNorm string, served []search.SearchResult, input [][]search.SearchResult, recordings search.RecordingIndex) {
	if len(recordings) == 0 {
		return
	}
	isrcOf := map[string]string{}
	for _, group := range input {
		for _, r := range group {
			for _, key := range sourceKeys(r) {
				isrcOf[key] = music.CanonicalISRC(r.ISRC)
			}
		}
	}
	f.Checked++
	merged := 0
	for _, r := range served {
		if r.Kind != search.ResultKindTrack {
			continue
		}
		first, second, found := differentRecordings(r, isrcOf, recordings)
		if !found {
			continue
		}
		merged++
		if len(f.Examples) < exampleLimit {
			f.Examples = append(f.Examples, Duplicate{QueryNorm: queryNorm, Above: first, Below: second + " in " + describe(r)})
		}
	}
	if merged > 0 {
		f.Queries++
		f.Merged += merged
	}
}

func writeFalseMerges(w io.Writer, label string, f FalseMerges) {
	if f.Checked == 0 {
		return
	}
	_, _ = fmt.Fprintf(w, "\nfalse merges (as served%s, one result holding two ISRCs that MusicBrainz puts on different recordings): %d merged results in %d of %d queries\n",
		label, f.Merged, f.Queries, f.Checked)
	writeExamples(w, f.Examples)
}

func differentRecordings(r search.SearchResult, isrcOf map[string]string, recordings search.RecordingIndex) (first, second string, found bool) {
	var isrcs []string
	for _, key := range sourceKeys(r) {
		if isrc := isrcOf[key]; isrc != "" {
			isrcs = append(isrcs, isrc)
		}
	}
	for i := range isrcs {
		for j := i + 1; j < len(isrcs); j++ {
			if same, known := recordings.Between(isrcs[i], isrcs[j]); known && !same {
				return isrcs[i], isrcs[j], true
			}
		}
	}
	return "", "", false
}
