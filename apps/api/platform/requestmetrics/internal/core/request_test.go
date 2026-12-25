package core_test

import (
	"altune/api/platform/requestmetrics/internal/core"
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestParseRequest_TheReasonABadRequestIsCountedUnder(t *testing.T) {
	cases := map[string]struct {
		status int
		reason string
		want   map[string]uint64
	}{
		"a reject reason says why it is bad":      {status: 401, reason: "expired", want: map[string]uint64{"expired": 1}},
		"a success has no reason":                 {status: 200, want: map[string]uint64{}},
		"399 with no reject reason has no reason": {status: 399, want: map[string]uint64{}},
		"400 with no reject reason is status_400": {status: 400, want: map[string]uint64{"status_400": 1}},
		"a 5xx with no reject reason is its code": {status: 503, want: map[string]uint64{"status_503": 1}},
		"599 with no reject reason is status_599": {status: 599, want: map[string]uint64{"status_599": 1}},
		"600 is no rejected status, so no reason": {status: 600, want: map[string]uint64{}},
		"600 drops its reject reason too":         {status: 600, reason: "malformed", want: map[string]uint64{}},
		"a reject reason spelled as another status's reason is its own status": {
			status: 401, reason: "status_503", want: map[string]uint64{"status_401": 1},
		},
		"a reject reason spelled as its own status's reason is that status": {
			status: 429, reason: "status_429", want: map[string]uint64{"status_429": 1},
		},
		"a reject reason spelled as the overflow's reason is its status": {
			status: 401, reason: "other", want: map[string]uint64{"status_401": 1},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ledger := newLedger(fixedNow)
			recordSeen(ledger, core.Seen{Method: "GET", Route: "/r", Status: c.status, RejectReason: c.reason})

			got := deltaOf(t, ledger.drainedDeltas(), "GET /r").Reasons

			if !maps.Equal(got, c.want) {
				t.Errorf("reasons of status %d with reason %q = %v, want %v", c.status, c.reason, got, c.want)
			}
		})
	}
}

func TestParseRequest_AnyAuthenticatedCountsASignedInRequestOrARejectThatCarriedAToken(t *testing.T) {
	cases := map[string]struct {
		seen core.Seen
		want uint64
	}{
		"a signed-in request counts": {seen: core.Seen{Status: 200, SignedIn: true}, want: 1},
		"a reject that carried a token counts": {
			seen: core.Seen{Status: 401, RejectReason: "expired", RejectCarriedToken: true}, want: 1,
		},
		"a signed-in request whose reject carried a token counts once": {
			seen: core.Seen{Status: 403, RejectReason: "forbidden", SignedIn: true, RejectCarriedToken: true}, want: 1,
		},
		"a request neither signed in nor carrying a token is left out": {
			seen: core.Seen{Status: 401, RejectReason: "missing"}, want: 0,
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ledger := newLedger(fixedNow)
			c.seen.Method, c.seen.Route = "GET", "/v1/me"
			recordSeen(ledger, c.seen)

			var got uint64
			for _, d := range ledger.drainedDeltas() {
				if d.Row == "any authenticated" {
					got = d.Count2xx + d.Count4xx + d.Count5xx
				}
			}

			if got != c.want {
				t.Errorf("any authenticated after one request signed in %t, its reject carrying a token %t = %d requests, want %d",
					c.seen.SignedIn, c.seen.RejectCarriedToken, got, c.want)
			}
		})
	}
}

func TestParseRequest_AMethodOutsideTheNineStandardOnesIsRecordedAsOther(t *testing.T) {
	cases := map[string]struct {
		method string
		want   string
	}{
		"GET is its own":                   {method: "GET", want: "GET /r"},
		"HEAD is its own":                  {method: "HEAD", want: "HEAD /r"},
		"POST is its own":                  {method: "POST", want: "POST /r"},
		"PUT is its own":                   {method: "PUT", want: "PUT /r"},
		"PATCH is its own":                 {method: "PATCH", want: "PATCH /r"},
		"DELETE is its own":                {method: "DELETE", want: "DELETE /r"},
		"OPTIONS is its own":               {method: "OPTIONS", want: "OPTIONS /r"},
		"CONNECT is its own":               {method: "CONNECT", want: "CONNECT /r"},
		"TRACE is its own":                 {method: "TRACE", want: "TRACE /r"},
		"a made-up method is _OTHER":       {method: "PROPFIND", want: "_OTHER /r"},
		"a method in lower case is _OTHER": {method: "get", want: "_OTHER /r"},
		"no method is _OTHER":              {method: "", want: "_OTHER /r"},
		"a 300-character method is _OTHER": {method: strings.Repeat("X", 300), want: "_OTHER /r"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			ledger := newLedger(fixedNow)
			recordSeen(ledger, core.Seen{Method: c.method, Route: "/r", Status: 200})

			got := rowNames(ledger.drainedDeltas())

			if !slices.Equal(got, []string{c.want}) {
				t.Errorf("rows of method %.20q = %q, want [%q]", c.method, got, c.want)
			}
		})
	}
}
