package jobs

import (
	"altune/api/download/internal/core"
	"sync"
)

type pendingClaim struct {
	claimed bool
	number  core.ClaimNumber
}

type pendingTracker struct {
	mu  sync.Mutex
	set map[string]pendingClaim
}

func newPendingTracker() *pendingTracker {
	return &pendingTracker{set: make(map[string]pendingClaim)}
}

func (p *pendingTracker) track(key string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, alreadyTracked := p.set[key]; alreadyTracked {
		return true
	}
	p.set[key] = pendingClaim{}
	return false
}

func (p *pendingTracker) claim(key string, number core.ClaimNumber) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, tracked := p.set[key]; tracked {
		p.set[key] = pendingClaim{claimed: true, number: number}
	}
}

func (p *pendingTracker) untrack(key string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.set, key)
}

func (p *pendingTracker) untrackClaim(key string, number core.ClaimNumber) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.set[key] == (pendingClaim{claimed: true, number: number}) {
		delete(p.set, key)
	}
}

func (p *pendingTracker) size() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.set)
}
