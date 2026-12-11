package eventfields_test

import (
	"altune/api/shared/eventfields"
	"strings"
	"testing"
)

func TestCheckStrictAcceptsDeclaredFieldsOnly(t *testing.T) {
	if err := eventfields.CheckStrict("oauth_finished", payload(t, `{"elapsed_ms":120,"signed_in":true,"failure_cause":null}`)); err != nil {
		t.Fatalf("want accepted, got %v", err)
	}
	if err := eventfields.CheckStrict("signin_submitted", payload(t, `{}`)); err != nil {
		t.Fatalf("want an empty payload accepted, got %v", err)
	}
}

func TestCheckStrictRefusesWhatCheckAllows(t *testing.T) {
	cases := map[string][2]string{
		"an undeclared field":           {"oauth_finished", `{"title":"anything"}`},
		"the implicit session id":       {"oauth_finished", `{"session_id":"abc"}`},
		"the implicit correlation id":   {"oauth_finished", `{"correlation_id":"abc"}`},
		"an event with no declaration":  {"not_in_catalog", `{}`},
		"a declared field out of range": {"oauth_finished", `{"elapsed_ms":-1}`},
		"rows where a scalar belongs":   {"oauth_finished", `{"elapsed_ms":[1]}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			if err := eventfields.CheckStrict(c[0], payload(t, c[1])); err == nil {
				t.Fatal("want refused, got accepted")
			}
		})
	}
}

func TestCheckStrictSkipsTheValueOfAListedFieldButNotItsName(t *testing.T) {
	if err := eventfields.CheckStrict("screen_view", payload(t, `{"route":"/sign-in","screen":"sign_in"}`), "screen"); err != nil {
		t.Fatalf("want the skipped screen accepted, got %v", err)
	}
	if err := eventfields.CheckStrict("screen_view", payload(t, `{"route":"/sign-in","extra":1}`), "screen"); err == nil {
		t.Fatal("want an undeclared field refused even with a skip list")
	}
}

func TestCheckStrictNamesASafeFieldAndNeverEchoesAnUnsafeOne(t *testing.T) {
	err := eventfields.CheckStrict("signin_submitted", payload(t, `{"email":"a"}`))
	if err == nil || !strings.Contains(err.Error(), "email") {
		t.Fatalf("want the field named, got %v", err)
	}
	err = eventfields.CheckStrict("signin_submitted", payload(t, `{"a b\u0007<script>":1}`))
	if err == nil || strings.Contains(err.Error(), "script") {
		t.Fatalf("want an unsafe field name left out of the message, got %v", err)
	}
}
