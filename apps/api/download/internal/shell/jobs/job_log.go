package jobs

import (
	"altune/api/download/internal/core"
	"altune/api/shared/clock"
	"altune/api/shared/ids"
	"sort"
	"sync"
	"sync/atomic"
)

const RecentJobCap = 20

type jobKey struct {
	track ids.TrackId
	claim core.ClaimNumber
}

func keyOf(job core.Job) jobKey { return jobKey{track: job.TrackID, claim: job.ClaimNumber} }

type jobLog struct {
	now       clock.Func
	mu        sync.Mutex
	jobs      map[jobKey]*core.JobRecord
	recent    []core.JobRecord
	succeeded atomic.Uint64
	failed    atomic.Uint64
}

func newJobLog(now clock.Func) *jobLog {
	return &jobLog{now: now, jobs: make(map[jobKey]*core.JobRecord)}
}

func (l *jobLog) register(key jobKey, sourceURL string) {
	l.mu.Lock()
	l.jobs[key] = &core.JobRecord{
		TrackID:     key.track,
		SourceURL:   sourceURL,
		State:       core.JobQueued,
		ScheduledAt: l.now(),
	}
	l.mu.Unlock()
}

func (l *jobLog) markRunning(key jobKey) {
	l.mu.Lock()
	if j := l.jobs[key]; j != nil {
		j.State = core.JobRunning
	}
	l.mu.Unlock()
}

func (l *jobLog) update(key jobKey, fn func(*core.JobRecord)) {
	l.mu.Lock()
	if j := l.jobs[key]; j != nil {
		fn(j)
	}
	l.mu.Unlock()
}

func (l *jobLog) stageOf(key jobKey) string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if j := l.jobs[key]; j != nil {
		return j.Stage
	}
	return ""
}

func (l *jobLog) countCompletion(state core.JobState) {
	switch state {
	case core.JobSucceeded:
		l.succeeded.Add(1)
	case core.JobFailed:
		l.failed.Add(1)
	case core.JobQueued, core.JobRunning, core.JobCancelled, core.JobRetrying, core.JobKept:
	}
}

func (l *jobLog) complete(key jobKey, state core.JobState, reason string) core.JobRecord {
	l.countCompletion(state)

	l.mu.Lock()
	defer l.mu.Unlock()
	j := l.jobs[key]
	if j == nil {
		j = &core.JobRecord{TrackID: key.track, ScheduledAt: l.now()}
	}
	delete(l.jobs, key)
	j.State = state
	j.Reason = reason
	j.ElapsedMs = l.now().Sub(j.ScheduledAt).Milliseconds()
	l.recent = append(l.recent, *j)
	if len(l.recent) > RecentJobCap {
		l.recent = l.recent[len(l.recent)-RecentJobCap:]
	}
	return *j
}

func (l *jobLog) counts() (succeeded, failed uint64) {
	return l.succeeded.Load(), l.failed.Load()
}

func (l *jobLog) snapshot() (jobs, recent []core.JobRecord) {
	l.mu.Lock()
	jobs = make([]core.JobRecord, 0, len(l.jobs))
	for _, j := range l.jobs {
		jr := *j
		jr.ElapsedMs = l.now().Sub(j.ScheduledAt).Milliseconds()
		jobs = append(jobs, jr)
	}
	recent = make([]core.JobRecord, len(l.recent))
	for i, j := range l.recent {
		recent[len(l.recent)-1-i] = j
	}
	l.mu.Unlock()

	sort.Slice(jobs, func(i, j int) bool { return jobs[i].ScheduledAt.Before(jobs[j].ScheduledAt) })
	return jobs, recent
}
