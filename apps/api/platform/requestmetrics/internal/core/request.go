package core

import (
	"strings"
	"time"
	"unicode/utf8"
)

type Method string

const OtherMethod Method = "_OTHER"

func ParseMethod(raw string) Method {
	switch raw {
	case "GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS", "CONNECT", "TRACE":
		return Method(raw)
	default:
		return OtherMethod
	}
}

type Route string

const (
	UnmatchedRoute Route = "unmatched"
	OverflowRoute  Route = "overflow"
)

func ParseRoute(raw string) Route {
	if raw == "" {
		return UnmatchedRoute
	}
	return Route(raw)
}

type RowName string

const authenticatedRowName RowName = "any authenticated"

const MaxRowNameLen = 200

type Row struct {
	method Method
	route  Route
}

func RowOf(method Method, route Route) Row {
	return Row{method: method, route: route}
}

func AuthenticatedRow() Row {
	return Row{route: Route(authenticatedRowName)}
}

func OverflowRow() Row {
	return Row{route: OverflowRoute}
}

func RowNamed(name RowName) Row {
	if method, route, ok := strings.Cut(string(name), " "); ok && ParseMethod(method) == Method(method) {
		return Row{method: Method(method), route: Route(route)}
	}
	return Row{route: Route(name)}
}

func (r Row) Name() RowName {
	if r.method == "" {
		return RowName(r.route)
	}
	return RowName(string(r.method) + " " + string(r.route))
}

func (r Row) NameLen() int {
	if r.method == "" {
		return utf8.RuneCountInString(string(r.route))
	}
	return utf8.RuneCountInString(string(r.method)) + 1 + utf8.RuneCountInString(string(r.route))
}

type Seen struct {
	Method        string
	Route         string
	Duration      time.Duration
	Status        int
	RejectReason  string
	Authenticated bool
}

type Request struct {
	method        Method
	route         Route
	latencyMs     int64
	bucket        int
	class         StatusClass
	reason        reason
	authenticated bool
}

func ParseRequest(s Seen) Request {
	latencyMs := max(s.Duration.Milliseconds(), 0)
	return Request{
		method:        ParseMethod(s.Method),
		route:         ParseRoute(s.Route),
		latencyMs:     latencyMs,
		bucket:        BucketIndex(latencyMs),
		class:         ClassOf(s.Status),
		reason:        reasonOf(s.Status, s.RejectReason),
		authenticated: s.Authenticated,
	}
}

const (
	firstRejectedStatus = 400
	pastTheLastStatus   = 600
)

func reasonOf(status int, rejectReason string) reason {
	switch {
	case status < firstRejectedStatus || status >= pastTheLastStatus:
		return ""
	case rejectReason != "":
		return reason(rejectReason)
	default:
		return reason(StatusReason(status))
	}
}

func (r Request) Method() Method { return r.method }

func (r Request) Route() Route { return r.route }

func (r Request) LatencyMs() int64 { return r.latencyMs }

func (r Request) Bucket() int { return r.bucket }

func (r Request) Class() StatusClass { return r.class }

func (r Request) RejectReason() string {
	if r.reason.fromStatus() {
		return ""
	}
	return string(r.reason)
}

func (r Request) Authenticated() bool { return r.authenticated }
