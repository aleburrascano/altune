package handler_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestTextParam_TakesTwoHundredRunesAndRefusesOneMore(t *testing.T) {
	router := unreleasedPageRouter(t, &scriptedUnreleased{})

	atCap := discServe(t, router, http.MethodGet, "/search/unreleased?q="+strings.Repeat("é", 200), nil)
	overCap := discServe(t, router, http.MethodGet, "/search/unreleased?q="+strings.Repeat("é", 201), nil)

	discAssertStatus(t, atCap, http.StatusOK)
	assertErrorCode(t, overCap, http.StatusBadRequest, "discovery.invalid_param")
}
