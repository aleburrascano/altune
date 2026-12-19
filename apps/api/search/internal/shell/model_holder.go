package shell

import (
	"altune/api/search/internal/core"
	"sync/atomic"
)

type Models struct {
	Matcher core.Matcher
	Votes   core.Votes
}

type ModelHolder struct {
	current atomic.Pointer[Models]
}

func NewModelHolder(matcher core.Matcher, votes core.Votes) *ModelHolder {
	h := &ModelHolder{}
	h.current.Store(&Models{Matcher: matcher, Votes: votes})
	return h
}

func (h *ModelHolder) Current() Models {
	return *h.current.Load()
}

func (h *ModelHolder) SwapMatcher(matcher core.Matcher) {
	h.swap(func(m *Models) { m.Matcher = matcher })
}

func (h *ModelHolder) SwapVotes(votes core.Votes) {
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
