package handler

import (
	apierror "altune/api/shared/apierror"
	"altune/api/shared/httpserver"
	"fmt"
	"math"
	"net/http"
	"strings"
	"unicode/utf8"
)

func invalidParam(detail string) error {
	return apierror.NewError(apierror.CodeDiscoveryInvalidParam, detail)
}

const maxTextParamRunes = 200

func textParam(w http.ResponseWriter, r *http.Request, param string) (string, bool) {
	value := strings.TrimSpace(httpserver.QueryString(r, param))
	if utf8.RuneCountInString(value) > maxTextParamRunes {
		httpserver.HandleServiceError(w, r, invalidParam(param+" is too long"))
		return "", false
	}
	return value, true
}

func limitOrDefault(w http.ResponseWriter, r *http.Request, param string, def int) (int, bool) {
	limit, ok := httpserver.QueryInt(w, r, param, def, 0, math.MaxInt32, apierror.CodeDiscoveryInvalidParam)
	if !ok {
		return 0, false
	}
	if limit == 0 {
		return def, true
	}
	return limit, true
}

func parseLimit(w http.ResponseWriter, r *http.Request, param string, def, maxLimit int) (int, bool) {
	limit, ok := limitOrDefault(w, r, param, def)
	if !ok {
		return 0, false
	}
	if limit > maxLimit {
		httpserver.HandleServiceError(w, r, invalidParam(fmt.Sprintf("%s must be between 0 and %d", param, maxLimit)))
		return 0, false
	}
	return limit, true
}
