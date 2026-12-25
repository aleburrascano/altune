package core

import (
	"strings"
	"time"
	"unicode/utf8"
)

type httpMethod string

const otherMethod httpMethod = "_OTHER"

func parseMethod(raw string) httpMethod {
	switch raw {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT", "TRACE":
		return httpMethod(raw)
	default:
		return otherMethod
	}
}

type Route string

const OverflowRoute Route = "overflow"

type RowName string

func (n RowName) InError() string {
	return strings.Replace(string(n), " /", ":/", 1)
}

const authenticatedRowName RowName = "any authenticated"

const MaxRowNameChars = 200

type rowKey struct {
	method httpMethod
	route  Route
}

func rowOf(method httpMethod, route Route) rowKey {
	return rowKey{method: method, route: route}
}

func authenticatedRow() rowKey {
	return rowKey{route: Route(authenticatedRowName)}
}

func overflowRow() rowKey {
	return rowKey{route: OverflowRoute}
}

func (r rowKey) name() RowName {
	if r.method == "" {
		return RowName(r.route)
	}
	return RowName(string(r.method) + " " + string(r.route))
}

func (r rowKey) nameChars() int {
	if r.method == "" {
		return utf8.RuneCountInString(string(r.route))
	}
	return utf8.RuneCountInString(string(r.method)) + 1 + utf8.RuneCountInString(string(r.route))
}

type Seen struct {
	Method             string
	Route              string
	Duration           time.Duration
	Status             int
	RejectReason       string
	SignedIn           bool
	RejectCarriedToken bool
}

type Request struct {
	method       httpMethod
	route        Route
	latencyMs    int64
	bucket       int
	class        StatusClass
	reason       reason
	carriedToken bool
}

func ParseRequest(s Seen) Request {
	latencyMs := max(s.Duration.Milliseconds(), 0)
	return Request{
		method:       parseMethod(s.Method),
		route:        Route(s.Route),
		latencyMs:    latencyMs,
		bucket:       bucketIndex(latencyMs),
		class:        classOf(s.Status),
		reason:       reasonOf(s.Status, s.RejectReason),
		carriedToken: s.SignedIn || s.RejectCarriedToken,
	}
}

const (
	firstRejectedStatus = 400
	pastTheLastStatus   = 600
)

func reasonOf(status int, rejectReason string) reason {
	switch {
	case status < firstRejectedStatus || status >= pastTheLastStatus:
		return reason{}
	case rejectReason != "" && !reservedReasonName(rejectReason):
		return reason{name: rejectReason}
	default:
		return reason{name: statusReason(status), ofStatus: true}
	}
}

func (r Request) Route() Route { return r.route }

func (r Request) LatencyMs() int64 { return r.latencyMs }

func (r Request) Class() StatusClass { return r.class }
