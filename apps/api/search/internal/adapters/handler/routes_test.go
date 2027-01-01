package handler_test

import (
	"altune/api/search/internal/adapters/handler"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	searchPrefix     = "/v1/search"
	searchLimitCount = 2
)

type specParameter struct {
	Name     string `json:"name"`
	In       string `json:"in"`
	Required bool   `json:"required"`
	Schema   struct {
		Type    string `json:"type"`
		Maximum *int   `json:"maximum"`
	} `json:"schema"`
}

type specOperation struct {
	Parameters []specParameter `json:"parameters"`
}

func readSpecPaths(t *testing.T) map[string]map[string]specOperation {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "openapi.json"))
	if err != nil {
		t.Fatalf("read the spec: %v", err)
	}
	var spec struct {
		Paths map[string]map[string]specOperation `json:"paths"`
	}
	if err := json.Unmarshal(raw, &spec); err != nil {
		t.Fatalf("parse the spec: %v", err)
	}
	return spec.Paths
}

func specURL(path string, op specOperation, param specParameter, value int) string {
	filled := strings.NewReplacer("{channel}", unreleasedChannel).Replace(strings.TrimPrefix(path, "/v1"))
	query := url.Values{}
	for _, p := range op.Parameters {
		if p.In == "query" && p.Required {
			query.Set(p.Name, "x")
		}
	}
	query.Set(param.Name, fmt.Sprint(value))
	return filled + "?" + query.Encode()
}

func TestSpecLimits_TheServerRejectsJustAboveEachMaximumTheSpecNames(t *testing.T) {
	checked := 0
	for path, operations := range readSpecPaths(t) {
		get, isGet := operations["get"]
		if !isGet || !strings.HasPrefix(path, searchPrefix) {
			continue
		}
		for _, param := range maximumBoundedParams(get) {
			checked++
			t.Run(path+"?"+param.Name, func(t *testing.T) {
				assertRejectsJustAboveMaximum(t, path, get, param)
			})
		}
	}
	if checked != searchLimitCount {
		t.Fatalf("checked %d search limits, want %d; a maximum went missing from the spec or a new one needs a place here", checked, searchLimitCount)
	}
}

func maximumBoundedParams(op specOperation) []specParameter {
	var bounded []specParameter
	for _, param := range op.Parameters {
		if param.In == "query" && param.Schema.Type == "integer" && param.Schema.Maximum != nil {
			bounded = append(bounded, param)
		}
	}
	return bounded
}

func assertRejectsJustAboveMaximum(t *testing.T, path string, get specOperation, param specParameter) {
	t.Helper()
	router := newSearchPaths(t).router
	unreleasedHandler, err := handler.NewUnreleasedHandler(&scriptedUnreleased{}, roomyLimit, findNow)
	if err != nil {
		t.Fatalf("NewUnreleasedHandler: %v", err)
	}
	unreleasedHandler.Mount(router)
	maximum := *param.Schema.Maximum

	atMax := discServe(t, router, http.MethodGet, specURL(path, get, param, maximum), nil)
	aboveMax := discServe(t, router, http.MethodGet, specURL(path, get, param, maximum+1), nil)

	if atMax.Code == http.StatusBadRequest {
		t.Errorf("%d, the spec maximum: status = 400 (%s), want it accepted", maximum, atMax.Body)
	}
	if aboveMax.Code != http.StatusBadRequest {
		t.Errorf("%d, one above the spec maximum: status = %d, want 400", maximum+1, aboveMax.Code)
	}
}
