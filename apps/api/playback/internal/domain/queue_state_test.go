package domain_test

import (
	"altune/api/playback/internal/domain"
	"altune/api/playback/internal/service"
	"altune/api/shared/clock"
	"altune/api/shared/errtest"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestNewQueueState_Validation(t *testing.T) {
	tests := []struct {
		name       string
		trackIds   []domain.TrackID
		currentIdx int
		positionMs int64
		wantErr    bool
		wantIdx    int
	}{
		{name: "valid in-range", trackIds: []domain.TrackID{canonicalTrackA, canonicalTrackB, canonicalTrackA}, currentIdx: 1, positionMs: 5000, wantIdx: 1},
		{name: "empty queue normalizes idx to 0", trackIds: []domain.TrackID{}, currentIdx: -1, positionMs: 0, wantIdx: 0},
		{name: "idx past end rejected", trackIds: []domain.TrackID{"a", "b"}, currentIdx: 2, positionMs: 0, wantErr: true},
		{name: "negative idx rejected", trackIds: []domain.TrackID{"a"}, currentIdx: -1, positionMs: 0, wantErr: true},
		{name: "negative position rejected", trackIds: []domain.TrackID{"a"}, currentIdx: 0, positionMs: -1, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state, err := domain.NewQueueState(domain.QueueStateInput{
				UserId:     testUser(),
				TrackIds:   tt.trackIds,
				CurrentIdx: tt.currentIdx,
				PositionMs: tt.positionMs,
			}, clock.Now())
			switch {
			case tt.wantErr && err == nil:
				t.Fatalf("expected error, got nil")
			case tt.wantErr:
				return
			case err != nil:
				t.Fatalf("unexpected error: %v", err)
			}
			if state.CurrentIdx != tt.wantIdx {
				t.Errorf("CurrentIdx = %d, want %d", state.CurrentIdx, tt.wantIdx)
			}
		})
	}
}

func TestResume_WithNothingStoredIsAnEmptyQueue(t *testing.T) {
	state, err := service.MustNewQueueService(&storeSpy{}, nil, clock.Now).Resume(t.Context(), testUser())
	if err != nil {
		t.Fatalf("Resume: %v", err)
	}
	if len(state.TrackIds) != 0 {
		t.Errorf("TrackIds = %v, want empty", state.TrackIds)
	}
	if state.CurrentIdx != 0 {
		t.Errorf("CurrentIdx = %d, want 0", state.CurrentIdx)
	}
	if state.RepeatMode != domain.RepeatOff {
		t.Errorf("RepeatMode = %v, want RepeatOff", state.RepeatMode)
	}
}

func TestQueueState_CurrentTrackId(t *testing.T) {
	tests := []struct {
		name      string
		trackIds  []domain.TrackID
		idx       int
		wantId    domain.TrackID
		wantFound bool
	}{
		{name: "first track", trackIds: []domain.TrackID{"a", "b"}, idx: 0, wantId: "a", wantFound: true},
		{name: "last track", trackIds: []domain.TrackID{"a", "b"}, idx: 1, wantId: "b", wantFound: true},
		{name: "empty queue", trackIds: []domain.TrackID{}, idx: 0},
		{name: "nil queue", trackIds: nil, idx: 0},
		{name: "bypassed: empty queue non-zero idx", trackIds: []domain.TrackID{}, idx: 2},
		{name: "bypassed: idx past end", trackIds: []domain.TrackID{"a"}, idx: 1},
		{name: "bypassed: negative idx", trackIds: []domain.TrackID{"a"}, idx: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			state := &domain.QueueState{TrackIds: tt.trackIds, CurrentIdx: tt.idx}
			gotId, gotFound := state.CurrentTrackId()
			if gotId != tt.wantId || gotFound != tt.wantFound {
				t.Errorf("CurrentTrackId() = (%q, %v), want (%q, %v)", gotId, gotFound, tt.wantId, tt.wantFound)
			}
		})
	}
}

func TestQueueState_CurrentTrackId_ConstructedEmptyQueueHasNone(t *testing.T) {
	state, err := domain.NewQueueState(domain.QueueStateInput{UserId: testUser(), CurrentIdx: 5}, clock.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id, ok := state.CurrentTrackId(); ok {
		t.Errorf("empty queue reported current track %q", id)
	}
}

func repeatIds(n int) []domain.TrackID {
	ids := make([]domain.TrackID, n)
	for i := range ids {
		ids[i] = canonicalTrackA
	}
	return ids
}

func TestNewQueueState_BoundsQueueLength(t *testing.T) {
	tests := []struct {
		name         string
		trackIds     []domain.TrackID
		naturalOrder []domain.TrackID
		wantErr      bool
	}{
		{name: "trackIds at limit accepted", trackIds: repeatIds(maxQueueLength)},
		{name: "trackIds over limit rejected", trackIds: repeatIds(maxQueueLength + 1), wantErr: true},
		{name: "naturalOrder at limit accepted", trackIds: repeatIds(maxQueueLength), naturalOrder: repeatIds(maxQueueLength)},
		{name: "naturalOrder over limit rejected", trackIds: repeatIds(1), naturalOrder: repeatIds(maxQueueLength + 1), wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := domain.NewQueueState(domain.QueueStateInput{
				UserId:       testUser(),
				TrackIds:     tt.trackIds,
				NaturalOrder: tt.naturalOrder,
			}, clock.Now())
			switch {
			case !tt.wantErr && err != nil:
				t.Fatalf("unexpected error: %v", err)
			case !tt.wantErr:
				return
			case err == nil:
				t.Fatal("expected over-limit queue to be rejected")
			}
			validationCode(t, err)
		})
	}
}

func TestNewQueueState_BoundsStringLength(t *testing.T) {
	huge := strings.Repeat("a", 500*1024)
	tests := []struct {
		name  string
		input domain.QueueStateInput
	}{
		{
			name:  "oversized trackIds element rejected",
			input: domain.QueueStateInput{UserId: testUser(), TrackIds: []domain.TrackID{domain.TrackID(huge)}},
		},
		{
			name:  "oversized naturalOrder element rejected",
			input: domain.QueueStateInput{UserId: testUser(), TrackIds: []domain.TrackID{"a"}, NaturalOrder: []domain.TrackID{domain.TrackID(huge)}},
		},
		{
			name:  "oversized sourceId rejected",
			input: domain.QueueStateInput{UserId: testUser(), SourceId: domain.SourceID(huge)},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := domain.NewQueueState(tt.input, clock.Now())
			if err == nil {
				t.Fatal("expected oversized queue string to be rejected")
			}
			validationCode(t, err)
		})
	}
}

func TestNewQueueState_AcceptsStringAtMaxLength(t *testing.T) {
	atLimit := "search:" + strings.Repeat("a", maxQueueStringBytes-len("search:"))
	_, err := domain.NewQueueState(domain.QueueStateInput{
		UserId:   testUser(),
		SourceId: domain.SourceID(atLimit),
	}, clock.Now())
	if err != nil {
		t.Fatalf("string at max length should be accepted: %v", err)
	}
}

func TestNewQueueState_RejectsNulBytes(t *testing.T) {
	tests := []struct {
		name  string
		input domain.QueueStateInput
	}{
		{
			name:  "nul in trackIds",
			input: domain.QueueStateInput{UserId: testUser(), TrackIds: []domain.TrackID{"a\x00b"}, CurrentIdx: 0},
		},
		{
			name:  "nul in naturalOrder",
			input: domain.QueueStateInput{UserId: testUser(), TrackIds: []domain.TrackID{"a"}, NaturalOrder: []domain.TrackID{"x\x00y"}},
		},
		{
			name:  "nul in sourceId",
			input: domain.QueueStateInput{UserId: testUser(), SourceId: "playlist:pid:na\x00me"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := domain.NewQueueState(tt.input, clock.Now())
			if err == nil {
				t.Fatal("expected NUL byte in string element to be rejected")
			}
			validationCode(t, err)
		})
	}
}

func stateFromInput(in domain.QueueStateInput) *domain.QueueState {
	return &domain.QueueState{
		UserId:       in.UserId,
		TrackIds:     in.TrackIds,
		CurrentIdx:   in.CurrentIdx,
		PositionMs:   in.PositionMs,
		Shuffled:     in.Shuffled,
		RepeatMode:   in.RepeatMode,
		SourceId:     in.SourceId,
		NaturalOrder: in.NaturalOrder,
	}
}

func TestQueueInvariants_ErrorNamesTheOffendingField(t *testing.T) {
	tests := []struct {
		name    string
		input   domain.QueueStateInput
		wantMsg string
	}{
		{
			name:    "negative positionMs",
			input:   domain.QueueStateInput{TrackIds: []domain.TrackID{"a"}, PositionMs: -1},
			wantMsg: "positionMs must be non-negative",
		},
		{
			name:    "trackIds over limit",
			input:   domain.QueueStateInput{TrackIds: repeatIds(maxQueueLength + 1)},
			wantMsg: "trackIds length",
		},
		{
			name:    "naturalOrder over limit",
			input:   domain.QueueStateInput{TrackIds: []domain.TrackID{"a"}, NaturalOrder: repeatIds(maxQueueLength + 1)},
			wantMsg: "naturalOrder length",
		},
		{
			name:    "nul in naturalOrder element",
			input:   domain.QueueStateInput{TrackIds: []domain.TrackID{"a"}, NaturalOrder: []domain.TrackID{"x\x00y"}},
			wantMsg: "naturalOrder contains a NUL byte",
		},
		{
			name:    "nul in sourceId",
			input:   domain.QueueStateInput{TrackIds: []domain.TrackID{"a"}, SourceId: "playlist:pid:na\x00me"},
			wantMsg: "sourceId contains a NUL byte",
		},
		{
			name:    "currentIdx past the end of trackIds",
			input:   domain.QueueStateInput{TrackIds: []domain.TrackID{"a", "b"}, CurrentIdx: 5},
			wantMsg: "currentIdx 5 out of range [0, 2)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := tt.input
			in.UserId = testUser()
			_, constructErr := domain.NewQueueState(in, clock.Now())
			validateErr := stateFromInput(in).Validate()

			for _, site := range []struct {
				name string
				err  error
			}{
				{name: "NewQueueState", err: constructErr},
				{name: "(*QueueState).Validate", err: validateErr},
			} {
				if site.err == nil {
					t.Fatalf("%s: expected an error, got nil", site.name)
				}
				if !strings.Contains(site.err.Error(), tt.wantMsg) {
					t.Errorf("%s: error = %q, want it to name %q", site.name, site.err.Error(), tt.wantMsg)
				}
			}
		})
	}
}

func TestNewQueueState_RejectsEmptyCurrentTrackId(t *testing.T) {
	_, err := domain.NewQueueState(domain.QueueStateInput{
		UserId:     testUser(),
		TrackIds:   []domain.TrackID{"a", ""},
		CurrentIdx: 1,
	}, clock.Now())
	if err == nil {
		t.Fatal("expected an empty current-track id to be rejected")
	}
	validationCode(t, err)
}

func TestQueueState_Validate_RejectsEmptyCurrentTrackId(t *testing.T) {
	state := &domain.QueueState{UserId: testUser(), TrackIds: []domain.TrackID{""}, CurrentIdx: 0}

	if err := state.Validate(); err == nil {
		t.Fatal("expected the pre-write check to reject an empty current-track id")
	}
}

func TestNewQueueState_AcceptsRealCurrentTrackId(t *testing.T) {
	state, err := domain.NewQueueState(domain.QueueStateInput{
		UserId:     testUser(),
		TrackIds:   []domain.TrackID{canonicalTrackA, canonicalTrackB},
		CurrentIdx: 1,
	}, clock.Now())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id, ok := state.CurrentTrackId(); !ok || id != canonicalTrackB {
		t.Errorf("CurrentTrackId() = (%q, %v), want (%q, true)", id, ok, canonicalTrackB)
	}
}

func TestQueueStateValidation_EachCauseHasItsOwnCode(t *testing.T) {
	oversized := strings.Repeat("a", maxQueueStringBytes+1)
	tests := []struct {
		name     string
		reject   func() error
		wantCode string
	}{
		{
			name:     "negative positionMs",
			reject:   rejectedState(domain.QueueStateInput{TrackIds: []domain.TrackID{"a"}, PositionMs: -1}),
			wantCode: "playback.position_ms_negative",
		},
		{
			name:     "trackIds over the length limit",
			reject:   rejectedState(domain.QueueStateInput{TrackIds: repeatIds(maxQueueLength + 1)}),
			wantCode: "playback.queue_too_long",
		},
		{
			name:     "oversized trackIds element",
			reject:   rejectedState(domain.QueueStateInput{TrackIds: []domain.TrackID{domain.TrackID(oversized)}}),
			wantCode: "playback.string_too_long",
		},
		{
			name:     "NUL byte in sourceId",
			reject:   rejectedState(domain.QueueStateInput{TrackIds: []domain.TrackID{"a"}, SourceId: "playlist:pid:na\x00me"}),
			wantCode: "playback.string_contains_nul",
		},
		{
			name:     "currentIdx past the end of trackIds",
			reject:   rejectedState(domain.QueueStateInput{TrackIds: []domain.TrackID{"a", "b"}, CurrentIdx: 5}),
			wantCode: "playback.current_idx_out_of_range",
		},
		{
			name:     "empty id at currentIdx",
			reject:   rejectedState(domain.QueueStateInput{TrackIds: []domain.TrackID{"a", ""}, CurrentIdx: 1}),
			wantCode: "playback.current_track_id_missing",
		},
		{
			name:     "unknown repeat mode",
			reject:   func() error { _, err := saveQueue(t, service.SaveQueueStateInput{RepeatMode: "sometimes"}); return err },
			wantCode: "playback.unknown_repeat_mode",
		},
	}

	codeOfCause := map[string]string{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validationCode(t, tt.reject())

			if got != tt.wantCode {
				t.Errorf("code = %q, want %q", got, tt.wantCode)
			}
			codeOfCause[tt.name] = got
		})
	}
	assertOneCodePerCause(t, codeOfCause)
}

func assertOneCodePerCause(t *testing.T, codeOfCause map[string]string) {
	t.Helper()
	causeOfCode := map[string]string{}
	for cause, code := range codeOfCause {
		if other, taken := causeOfCode[code]; taken {
			t.Errorf("%q and %q both return %q, so a client cannot tell them apart", cause, other, code)
		}
		causeOfCode[code] = cause
	}
}

func rejectedState(in domain.QueueStateInput) func() error {
	return func() error {
		in.UserId = testUser()
		_, err := domain.NewQueueState(in, clock.Now())
		return errtest.Surface(err)
	}
}

func TestQueueStateValidation_IsAnInvalidInputWithItsOwnCode(t *testing.T) {
	_, err := domain.NewQueueState(domain.QueueStateInput{UserId: testUser(), TrackIds: []domain.TrackID{"a"}, PositionMs: -1}, clock.Now())

	if got := validationCode(t, err); got != "playback.position_ms_negative" {
		t.Fatalf("code = %q, want playback.position_ms_negative", got)
	}
}

func TestNewQueueState_StoresTrackIdsInCanonicalForm(t *testing.T) {
	state, err := domain.NewQueueState(domain.QueueStateInput{
		UserId:       testUser(),
		TrackIds:     []domain.TrackID{"3F2504E0-4F89-11D3-9A0C-0305E82C3301", "{6ba7b810-9dad-11d1-80b4-00c04fd430c8}"},
		NaturalOrder: []domain.TrackID{"urn:uuid:6ba7b810-9dad-11d1-80b4-00c04fd430c8", "3f2504e04f8911d39a0c0305e82c3301"},
		Shuffled:     true,
	}, clock.Now())
	if err != nil {
		t.Fatalf("NewQueueState: %v", err)
	}

	if got := joinIDs(state.TrackIds); got != canonicalTrackA+","+canonicalTrackB {
		t.Errorf("TrackIds = %s, want the canonical lowercase form", got)
	}
	if got := joinIDs(state.NaturalOrder); got != canonicalTrackB+","+canonicalTrackA {
		t.Errorf("NaturalOrder = %s, want the canonical lowercase form", got)
	}
}

func TestNewQueueState_RejectsGarbageTrackIds(t *testing.T) {
	tests := []struct {
		name     string
		input    domain.QueueStateInput
		wantCode string
	}{
		{
			name:     "unparseable track id",
			input:    domain.QueueStateInput{TrackIds: []domain.TrackID{"not-a-uuid"}},
			wantCode: "playback.malformed_track_id",
		},
		{
			name:     "empty element away from currentIdx",
			input:    domain.QueueStateInput{TrackIds: []domain.TrackID{canonicalTrackA, ""}},
			wantCode: "playback.malformed_track_id",
		},
		{
			name:     "unparseable naturalOrder element",
			input:    domain.QueueStateInput{TrackIds: []domain.TrackID{canonicalTrackA}, NaturalOrder: []domain.TrackID{"x"}},
			wantCode: "playback.malformed_track_id",
		},
		{
			name:     "naturalOrder holding another track",
			input:    domain.QueueStateInput{TrackIds: []domain.TrackID{canonicalTrackA}, NaturalOrder: []domain.TrackID{canonicalTrackB}},
			wantCode: "playback.natural_order_mismatch",
		},
		{
			name:     "naturalOrder missing a repeated track",
			input:    domain.QueueStateInput{TrackIds: []domain.TrackID{canonicalTrackA, canonicalTrackA}, NaturalOrder: []domain.TrackID{canonicalTrackA}},
			wantCode: "playback.natural_order_mismatch",
		},
		{
			name:     "shuffled queue without a natural order",
			input:    domain.QueueStateInput{TrackIds: []domain.TrackID{canonicalTrackA}, Shuffled: true},
			wantCode: "playback.natural_order_mismatch",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := validationCode(t, rejectedState(tt.input)())

			if got != tt.wantCode {
				t.Errorf("code = %q, want %q", got, tt.wantCode)
			}
		})
	}
}

func TestNewQueueState_UnshuffledQueueMayOmitNaturalOrder(t *testing.T) {
	state, err := domain.NewQueueState(domain.QueueStateInput{UserId: testUser(), TrackIds: []domain.TrackID{canonicalTrackA, canonicalTrackB}}, clock.Now())
	if err != nil {
		t.Fatalf("an unshuffled queue with no natural order must still save: %v", err)
	}
	if len(state.NaturalOrder) != 0 {
		t.Errorf("NaturalOrder = %v, want it left empty", state.NaturalOrder)
	}
}

const canonicalTrackC = "1b9d6bcd-bbfd-4b2d-9b5d-ab8dfbbd4bed"

var specTrackIds = map[string]domain.TrackID{"a": canonicalTrackA, "b": canonicalTrackB, "c": canonicalTrackC}

type clientSavedQueue struct {
	TrackIds     []string `json:"trackIds"`
	NaturalOrder []string `json:"naturalOrder"`
	CurrentIndex int      `json:"currentIndex"`
	PositionMs   int64    `json:"positionMs"`
	Shuffled     bool     `json:"shuffled"`
	Repeat       string   `json:"repeat"`
}

func clientSavedQueues(t *testing.T) map[string]clientSavedQueue {
	t.Helper()
	raw, err := os.ReadFile("../../../../../spec/cases/playback/saved-queue.json")
	if err != nil {
		t.Fatalf("read the shared saved-queue cases: %v", err)
	}
	var cases struct {
		ToSave []struct {
			Name   string            `json:"name"`
			Expect *clientSavedQueue `json:"expect"`
		} `json:"toSave"`
	}
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("decode the shared saved-queue cases: %v", err)
	}
	saved := map[string]clientSavedQueue{}
	for _, c := range cases.ToSave {
		if c.Expect != nil {
			saved[c.Name] = *c.Expect
		}
	}
	if len(saved) == 0 {
		t.Fatal("the shared cases list no queue a client saves")
	}
	return saved
}

func specTracks(t *testing.T, keys []string) []domain.TrackID {
	t.Helper()
	tracks := make([]domain.TrackID, len(keys))
	for i, key := range keys {
		id, known := specTrackIds[key]
		if !known {
			t.Fatalf("the shared cases name track %q, which this test maps to no id", key)
		}
		tracks[i] = id
	}
	return tracks
}

func TestNewQueueState_AcceptsEveryQueueTheClientsSave(t *testing.T) {
	for name, sent := range clientSavedQueues(t) {
		t.Run(name, func(t *testing.T) {
			repeat, err := domain.ParseRepeatMode(sent.Repeat)
			if err != nil {
				t.Fatalf("ParseRepeatMode(%q): %v", sent.Repeat, err)
			}
			in := domain.QueueStateInput{
				UserId:       testUser(),
				TrackIds:     specTracks(t, sent.TrackIds),
				CurrentIdx:   sent.CurrentIndex,
				PositionMs:   sent.PositionMs,
				Shuffled:     sent.Shuffled,
				RepeatMode:   repeat,
				NaturalOrder: specTracks(t, sent.NaturalOrder),
			}

			state, err := domain.NewQueueState(in, clock.Now())
			if err != nil {
				t.Fatalf("NewQueueState refused a queue the clients save: %v", err)
			}
			if !slices.Equal(state.TrackIds, in.TrackIds) || !slices.Equal(state.NaturalOrder, in.NaturalOrder) {
				t.Errorf("stored tracks %v natural %v, want %v natural %v", state.TrackIds, state.NaturalOrder, in.TrackIds, in.NaturalOrder)
			}
			if state.CurrentIdx != in.CurrentIdx || state.PositionMs != in.PositionMs || state.Shuffled != in.Shuffled || state.RepeatMode != repeat {
				t.Errorf("stored %+v, want index %d, %d ms, shuffled %v, repeat %v", state, in.CurrentIdx, in.PositionMs, in.Shuffled, repeat)
			}
		})
	}
}
