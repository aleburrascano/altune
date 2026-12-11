package apispec_test

import (
	"altune/api/shared/apierror"
	"altune/api/shared/apispec"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

func buildWithAuthCodes(t *testing.T, r chi.Routes) map[string]any {
	t.Helper()
	out, err := apispec.Build(r, apierror.CodeAuthTokenMissing)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(out, &doc); err != nil {
		t.Fatalf("the document is not JSON: %v", err)
	}
	return doc
}

func TestBuild_EmitsSecurityRateAndIdempotencyOfEachOperation(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/open", noop, apispec.Auth(apispec.AuthPublic), apispec.Rate("open-reads"), apispec.Status(http.StatusNoContent))
		apispec.Get(r, "/mine", noop, asUser, unthrottled, apispec.Status(http.StatusNoContent))
		apispec.Get(r, "/ops", noop, apispec.Auth(apispec.AuthOperator), unthrottled, apispec.Status(http.StatusNoContent))
		apispec.Put(r, "/once", noop, asUser, unthrottled, apispec.Write(apispec.WriteOnce), apispec.NoBody(), apispec.Status(http.StatusNoContent))
		apispec.Put(r, "/key", noop, asUser, unthrottled, apispec.Write(apispec.WriteKey), apispec.IdempotencyKey(64), apispec.NoBody(),
			apispec.Status(http.StatusNoContent))
		apispec.Post(r, "/noop", noop, asUser, unthrottled, apispec.Write(apispec.WriteNoop), apispec.NoBody(), apispec.Status(http.StatusNoContent))
	})

	doc := buildWithAuthCodes(t, r)

	cases := []struct {
		path, method, security, rate, idempotency string
	}{
		{"/v1/open", "get", `[]`, "open-reads", ""},
		{"/v1/mine", "get", `[{"bearerAuth":[]}]`, "none", ""},
		{"/v1/ops", "get", `[{"bearerAuth":["operator"]}]`, "none", ""},
		{"/v1/once", "put", `[{"bearerAuth":[]}]`, "none", "once"},
		{"/v1/key", "put", `[{"bearerAuth":[]}]`, "none", "key"},
		{"/v1/noop", "post", `[{"bearerAuth":[]}]`, "none", "no-effect"},
	}
	for _, tc := range cases {
		op := at(t, doc, "paths", tc.path, tc.method).(map[string]any)
		got, err := json.Marshal(op["security"])
		if err != nil || string(got) != tc.security {
			t.Errorf("%s security = %s, want %s", tc.path, got, tc.security)
		}
		if op["x-rate-limit"] != tc.rate {
			t.Errorf("%s x-rate-limit = %v, want %s", tc.path, op["x-rate-limit"], tc.rate)
		}
		if got, _ := op["x-idempotency"].(string); got != tc.idempotency {
			t.Errorf("%s x-idempotency = %q, want %q", tc.path, got, tc.idempotency)
		}
	}
	scheme := at(t, doc, "components", "securitySchemes", "bearerAuth").(map[string]any)
	if scheme["type"] != "http" || scheme["scheme"] != "bearer" {
		t.Errorf("bearerAuth = %v, want an http bearer scheme", scheme)
	}
}

func TestBuild_ListsTheAuthErrorsOnlyOnARouteThatNeedsAToken(t *testing.T) {
	r := v1(t, func(r chi.Router) {
		apispec.Get(r, "/open", noop, apispec.Auth(apispec.AuthPublic), unthrottled, apispec.Status(http.StatusNoContent))
		apispec.Get(r, "/mine", noop, asUser, unthrottled, apispec.Status(http.StatusNoContent))
	})

	doc := buildWithAuthCodes(t, r)

	if _, listed := at(t, doc, "paths", "/v1/open", "get", "responses").(map[string]any)["401"]; listed {
		t.Error("a public route lists a 401")
	}
	if _, listed := at(t, doc, "paths", "/v1/mine", "get", "responses").(map[string]any)["401"]; !listed {
		t.Error("a user route lists no 401")
	}
}

func TestBuild_FailsOnARouteThatLeavesOutPartOfItsContract(t *testing.T) {
	cases := map[string]struct {
		register func(r chi.Router)
		want     string
	}{
		"no auth": {
			func(r chi.Router) {
				apispec.Get(r, "/a", noop, unthrottled, apispec.Status(http.StatusNoContent))
			},
			"GET /v1/a: declares no Auth",
		},
		"unknown auth": {
			func(r chi.Router) {
				apispec.Get(r, "/a", noop, apispec.Auth("admin"), unthrottled, apispec.Status(http.StatusNoContent))
			},
			`unknown auth level "admin"`,
		},
		"no rate": {
			func(r chi.Router) {
				apispec.Get(r, "/a", noop, asUser, apispec.Status(http.StatusNoContent))
			},
			"GET /v1/a: declares no Rate",
		},
		"rate class spelled badly": {
			func(r chi.Router) {
				apispec.Get(r, "/a", noop, asUser, apispec.Rate("Search Fast"), apispec.Status(http.StatusNoContent))
			},
			`rate class "Search Fast"`,
		},
		"write without a kind": {
			func(r chi.Router) {
				apispec.Delete(r, "/a", noop, asUser, unthrottled, apispec.Status(http.StatusNoContent))
			},
			"DELETE /v1/a: is a write and declares no Write",
		},
		"unknown write kind": {
			func(r chi.Router) {
				apispec.Delete(r, "/a", noop, asUser, unthrottled, apispec.Write("maybe"), apispec.Status(http.StatusNoContent))
			},
			`unknown write kind "maybe"`,
		},
		"read with a write kind": {
			func(r chi.Router) {
				apispec.Get(r, "/a", noop, asUser, unthrottled, natural, apispec.Status(http.StatusNoContent))
			},
			"is a read but declares Write(natural)",
		},
		"key kind without a key header": {
			func(r chi.Router) {
				apispec.Delete(r, "/a", noop, asUser, unthrottled, apispec.Write(apispec.WriteKey), apispec.Status(http.StatusNoContent))
			},
			"declares Write(WriteKey) but no IdempotencyKey",
		},
		"read with the no-effect kind": {
			func(r chi.Router) {
				apispec.Get(r, "/a", noop, asUser, unthrottled, apispec.Write(apispec.WriteNoop), apispec.Status(http.StatusNoContent))
			},
			"is a read but declares Write(no-effect)",
		},
		"key header on a natural write": {
			func(r chi.Router) {
				apispec.Delete(r, "/a", noop, asUser, unthrottled, natural, apispec.IdempotencyKey(10), apispec.Status(http.StatusNoContent))
			},
			"declares IdempotencyKey but Write(natural)",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			msg := buildErr(t, v1(t, tc.register))

			if !strings.Contains(msg, tc.want) {
				t.Errorf("error = %q, want it to contain %q", msg, tc.want)
			}
		})
	}
}
