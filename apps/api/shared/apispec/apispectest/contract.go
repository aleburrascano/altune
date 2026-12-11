package apispectest

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	bearerScheme   = "bearerAuth"
	operatorRole   = "operator"
	replayKey      = "apispectest-replay-key"
	idempotencyKey = "Idempotency-Key"
	stubID         = "00000000-0000-4000-8000-000000000001"
	writeOnce      = "once"
	writeKey       = "key"
	writeNatural   = "natural"
	writeNoop      = "no-effect"
	authPublic     = "public"
	authUser       = "user"
	authOperator   = "operator"
)

var pathParam = regexp.MustCompile(`\{[^}]+\}`)

type Operation struct {
	Method    string
	Path      string
	Auth      string
	Rate      string
	Write     string
	Lists401  bool
	Successes []int
}

type Replay struct {
	Target string
	Header http.Header
	Body   []byte
	State  func() string
}

type contextT interface {
	T
	Context() context.Context
}

func Operations(t T, spec []byte) []Operation {
	t.Helper()
	var doc struct {
		Paths map[string]map[string]struct {
			Security  []map[string][]string      `json:"security"`
			Rate      string                     `json:"x-rate-limit"`
			Write     string                     `json:"x-idempotency"`
			Responses map[string]json.RawMessage `json:"responses"`
		} `json:"paths"`
	}
	if err := json.Unmarshal(spec, &doc); err != nil {
		t.Fatalf("the spec is not JSON: %v", err)
	}
	var ops []Operation
	for path, methods := range doc.Paths {
		for method, op := range methods {
			_, lists401 := op.Responses["401"]
			ops = append(ops, Operation{
				Method: strings.ToUpper(method), Path: path, Auth: authOf(op.Security),
				Rate: op.Rate, Write: op.Write, Lists401: lists401, Successes: successesOf(op.Responses),
			})
		}
	}
	sort.Slice(ops, func(i, j int) bool {
		if ops[i].Path != ops[j].Path {
			return ops[i].Path < ops[j].Path
		}
		return ops[i].Method < ops[j].Method
	})
	if len(ops) == 0 {
		t.Fatalf("the spec holds no operation, so a check over its operations would check nothing")
	}
	return ops
}

func successesOf(responses map[string]json.RawMessage) []int {
	var codes []int
	for status := range responses {
		if code, err := strconv.Atoi(status); err == nil && code >= http.StatusOK && code < http.StatusMultipleChoices {
			codes = append(codes, code)
		}
	}
	sort.Ints(codes)
	return codes
}

func sameReplayedStatus(op Operation, first, second int) bool {
	return first == second || (slices.Contains(op.Successes, first) && slices.Contains(op.Successes, second))
}

func authOf(security []map[string][]string) string {
	for _, requirement := range security {
		roles, bearer := requirement[bearerScheme]
		switch {
		case !bearer:
			continue
		case len(roles) == 1 && roles[0] == operatorRole:
			return authOperator
		default:
			return authUser
		}
	}
	return authPublic
}

func RefusesWithoutAToken(t contextT, h http.Handler, spec []byte, skipPrefixes ...string) {
	t.Helper()
	checked := 0
	for _, op := range Operations(t, spec) {
		if hasPrefix(op.Path, skipPrefixes) {
			continue
		}
		needsToken := op.Auth != authPublic
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), op.Method, filled(op.Path), nil))

		if refused := rec.Code == http.StatusUnauthorized; refused != needsToken {
			t.Errorf("%s %s: the spec says auth is %s, but a request with no token answered %d", op.Method, op.Path, op.Auth, rec.Code)
		}
		if op.Lists401 != needsToken {
			t.Errorf("%s %s: the spec says auth is %s, but it lists a 401 = %v", op.Method, op.Path, op.Auth, op.Lists401)
		}
		checked++
	}
	if checked == 0 {
		t.Fatalf("every operation was skipped, so this check checked nothing")
	}
}

func ReplaysWrites(t contextT, h http.Handler, spec []byte, replays map[string]Replay) {
	t.Helper()
	known := map[string]bool{}
	for _, op := range Operations(t, spec) {
		id := op.Method + " " + op.Path
		known[id] = true
		replay, given := replays[id]
		switch {
		case op.Write == "" || op.Write == writeOnce:
			if given {
				t.Errorf("%s: a replay is given for an operation that is %s", id, describeWrite(op.Write))
			}
		case !given:
			t.Errorf("%s: a %s write has no replay, so nothing proves a repeat is safe", id, op.Write)
		default:
			replayOne(t, h, op, replay)
		}
	}
	for id := range replays {
		if !known[id] {
			t.Errorf("%s: a replay is given for an operation the spec does not hold", id)
		}
	}
}

func replayOne(t contextT, h http.Handler, op Operation, replay Replay) {
	t.Helper()
	id := op.Method + " " + op.Path
	if (op.Write == writeNatural || op.Write == writeNoop) && replay.State == nil {
		t.Errorf("%s: a %s write needs a State to compare the end state", id, op.Write)
		return
	}
	state := func() string {
		if replay.State == nil {
			return ""
		}
		return replay.State()
	}
	before := state()
	first := send(t, h, op, replay)
	after1 := state()
	if op.Write == writeNoop && after1 != before {
		t.Errorf("%s: declared %s, but the first call changed the state from %q to %q", id, writeNoop, before, after1)
	}
	second := send(t, h, op, replay)
	if first.Code >= http.StatusInternalServerError || second.Code >= http.StatusInternalServerError {
		t.Errorf("%s: the replay answered %d then %d", id, first.Code, second.Code)
	}
	if op.Write == writeKey && (!sameReplayedStatus(op, first.Code, second.Code) || !bytes.Equal(first.Body.Bytes(), second.Body.Bytes())) {
		t.Errorf("%s: the same key answered %d %q then %d %q, want the same response", id, first.Code, first.Body, second.Code, second.Body)
	}
	if after2 := state(); after2 != after1 {
		t.Errorf("%s: the end state after a repeat is %q, want %q", id, after2, after1)
	}
}

func send(t contextT, h http.Handler, op Operation, replay Replay) *httptest.ResponseRecorder {
	t.Helper()
	target := replay.Target
	if target == "" {
		target = filled(op.Path)
	}
	req := httptest.NewRequestWithContext(t.Context(), op.Method, target, bytes.NewReader(replay.Body))
	for name, values := range replay.Header {
		req.Header[name] = values
	}
	if op.Write == writeKey {
		req.Header.Set(idempotencyKey, replayKey)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func describeWrite(kind string) string {
	if kind == "" {
		return "a read"
	}
	return kind
}

func filled(path string) string { return pathParam.ReplaceAllString(path, stubID) }

func hasPrefix(path string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}
