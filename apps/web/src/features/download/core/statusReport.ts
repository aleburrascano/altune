import type { Attempt } from '@features/download/core/attempt';
import type { ErrorReason } from '@features/download/core/errorReason';
import type { LifecycleEvent } from '@features/download/core/lifecycle';
import type { Phase } from '@features/download/core/phase';
import { phaseRank } from '@features/download/core/phase';

export interface AcquisitionFacts {
  readonly queueWaitMs: number | null;
  readonly searchMs: number | null;
  readonly selectMs: number | null;
  readonly downloadMs: number | null;
  readonly verifyMs: number | null;
  readonly tagMs: number | null;
  readonly storeMs: number | null;
  readonly updateTrackMs: number | null;
}

interface ReadyReport {
  readonly status: 'ready';
  readonly attempt: Attempt;
  readonly facts: AcquisitionFacts | null;
}

interface FailedReport {
  readonly status: 'failed';
  readonly attempt: Attempt;
  readonly reason: ErrorReason;
  readonly facts: AcquisitionFacts | null;
}

export type EndReport = ReadyReport | FailedReport;

export type TrackStatusReport =
  | EndReport
  | { readonly status: 'pending' | 'replacing' | 'missing' | 'unknown' };

export type EndEvent = Extract<LifecycleEvent, { type: 'completed' | 'failed' }>;

export function isEnd(event: LifecycleEvent): event is EndEvent {
  return event.type === 'completed' || event.type === 'failed';
}

export function endsRun(event: LifecycleEvent): boolean {
  return isEnd(event) || event.type === 'replaceFailed' || event.type === 'deleted';
}

export function announcedEnd(event: EndEvent): EndReport {
  const { attempt } = event;
  return event.type === 'completed'
    ? { status: 'ready', attempt, facts: null }
    : { status: 'failed', attempt, reason: event.reason, facts: null };
}

export function endOf(report: TrackStatusReport, announced: EndEvent): EndReport | null {
  switch (report.status) {
    case 'ready':
    case 'failed':
      return report;
    case 'pending':
    case 'replacing':
      return null;
    case 'missing':
    case 'unknown':
      return announcedEnd(announced);
  }
}

export function checkedEvent(trackId: string, report: TrackStatusReport): LifecycleEvent | null {
  switch (report.status) {
    case 'ready':
      return { type: 'completed', trackId, attempt: report.attempt };
    case 'failed':
      return { type: 'failed', trackId, reason: report.reason, attempt: report.attempt };
    case 'missing':
      return { type: 'deleted', trackId };
    case 'pending':
    case 'replacing':
    case 'unknown':
      return null;
  }
}

export function reportedPhase(event: LifecycleEvent): Phase | null {
  switch (event.type) {
    case 'started':
      return 'finding';
    case 'completed':
      return 'finishing';
    case 'failed':
      return 'failed';
    case 'listed':
    case 'progressed':
    case 'deleted':
    case 'dismissed':
    case 'failedCleared':
    case 'replaceFailed':
    case 'retrySent':
    case 'retried':
    case 'retryRefused':
    case 'signedOut':
    case 'timer':
      return null;
  }
}

export function confirms(shown: Phase | undefined, expected: Phase): boolean {
  if (shown === undefined) return false;
  if (shown === 'failed' || expected === 'failed') return shown === expected;
  return phaseRank(shown) >= phaseRank(expected);
}
