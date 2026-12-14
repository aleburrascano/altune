package service

import (
	"altune/api/search/internal/domain"
	"sync/atomic"
)

type Models struct {
	Matcher domain.Matcher
	Votes   domain.Votes
}

type ModelHolder struct {
	current atomic.Pointer[Models]
}

func NewModelHolder(matcher domain.Matcher, votes domain.Votes) *ModelHolder {
	h := &ModelHolder{}
	h.current.Store(&Models{Matcher: matcher, Votes: votes})
	return h
}

func (h *ModelHolder) Current() Models {
	return *h.current.Load()
}

func (h *ModelHolder) SwapMatcher(matcher domain.Matcher) {
	h.swap(func(m *Models) { m.Matcher = matcher })
}

func (h *ModelHolder) SwapVotes(votes domain.Votes) {
	h.swap(func(m *Models) { m.Votes = votes })
}

func (h *ModelHolder) swap(change func(*Models)) {
	for {
		old := h.current.Load()
		next := *old
		change(&next)
		if h.current.CompareAndSwap(old, &next) {
			return
		}
	}
}
