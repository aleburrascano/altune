package jobs

import (
	"altune/api/download/internal/core"
	"sync"
)

type pendingJob struct {
	kind    core.JobKind
	claimed bool
	number  core.ClaimNumber
}

type pendingTracker struct {
	mu  sync.Mutex
	set map[string]pendingJob
}

func newPendingTracker() *pendingTracker {
	return &pendingTracker{set: make(map[string]pendingJob)}
}

func (p *pendingTracker) track(key string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, alreadyTracked := p.set[key]; alreadyTracked {
		return true
	}
	p.set[key] = pendingJob{}
	return false
}

func (p *pendingTracker) accepted(key string, kind core.JobKind) {
	p.mu.Lock()
	defer p.mu.Unlock()
	job, tracked := p.set[key]
	if tracked && (!job.claimed || job.kind != kind) {
		p.set[key] = pendingJob{kind: kind}
	}
}

func (p *pendingTracker) claim(key string, kind core.JobKind, number core.ClaimNumber) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, tracked := p.set[key]; tracked {
		p.set[key] = pendingJob{kind: kind, claimed: true, number: number}
	}
}

func (p *pendingTracker) finished(key string, kind core.JobKind, number core.ClaimNumber) {
	p.mu.Lock()
	defer p.mu.Unlock()
	job := p.set[key]
	if job == (pendingJob{kind: kind, claimed: true, number: number}) || job == (pendingJob{kind: kind}) {
		delete(p.set, key)
	}
}

func (p *pendingTracker) untrack(key string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.set, key)
}

func (p *pendingTracker) size() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.set)
}
