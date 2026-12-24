package httpserver

import (
	"context"
	"net/http"
	"slices"
	"sync"

	"github.com/go-chi/chi/v5"
)

type requestScopeKey struct{}

type requestScope struct {
	mu        sync.Mutex
	userID    string
	rejected  string
	finishers []func(Outcome)
	inner     *http.Request
	routing   *chi.Context
	matched   string
}

func (s *requestScope) setInner(r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inner = r
}

func innermostContext(ctx context.Context) context.Context {
	scope, ok := ctx.Value(requestScopeKey{}).(*requestScope)
	if !ok {
		return ctx
	}
	scope.mu.Lock()
	defer scope.mu.Unlock()
	if scope.inner == nil {
		return ctx
	}
	return scope.inner.Context()
}

func (s *requestScope) addFinisher(finish func(Outcome)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.finishers = append(s.finishers, finish)
}

func (s *requestScope) routeFinishers() []func(Outcome) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.finishers)
}

func withRequestScope(ctx context.Context) (context.Context, *requestScope) {
	scope := &requestScope{routing: chi.RouteContext(ctx)}
	return context.WithValue(ctx, requestScopeKey{}, scope), scope
}

func (s *requestScope) user() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.userID
}

func (s *requestScope) route() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.routing != nil {
		return s.routing.RoutePattern()
	}
	return s.matched
}

func (s *requestScope) endRouting() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.matched = s.routing.RoutePattern()
	s.routing = nil
	return s.matched
}

func (s *requestScope) reason() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rejected
}

func RecordRejectReason(ctx context.Context, reason string) {
	scope, ok := ctx.Value(requestScopeKey{}).(*requestScope)
	if !ok {
		return
	}
	scope.mu.Lock()
	defer scope.mu.Unlock()
	scope.rejected = reason
}

func RecordRequestUser(ctx context.Context, userID string) {
	scope, ok := ctx.Value(requestScopeKey{}).(*requestScope)
	if !ok {
		return
	}
	scope.mu.Lock()
	defer scope.mu.Unlock()
	scope.userID = userID
}
