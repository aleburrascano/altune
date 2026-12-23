import type { LifecycleEvent } from '@features/download/core/lifecycle';
import type { Phase } from '@features/download/core/phase';
import { phaseRank } from '@features/download/core/phase';

export type ReportedStatus = 'pending' | 'ready' | 'failed' | 'missing' | 'unknown';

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

export interface TrackStatusReport {
  readonly status: ReportedStatus;
  readonly failureReason: string | null;
  readonly facts: AcquisitionFacts | null;
}

export type Outcome = 'completed' | 'failed';

export function outcomeOf(report: TrackStatusReport, announced: Outcome): Outcome | null {
  if (report.status === 'ready') return 'completed';
  if (report.status === 'failed') return 'failed';
  return report.status === 'pending' ? null : announced;
}

export function confirms(shown: Phase | undefined, expected: Phase | null): boolean {
  if (shown === undefined || expected === null) return false;
  if (shown === 'failed' || expected === 'failed') return shown === expected;
  return phaseRank(shown) >= phaseRank(expected);
}

export function expectedPhase(event: LifecycleEvent): Phase | null {
  switch (event.type) {
    case 'started':
      return 'finding';
    case 'progressed':
      return event.phase;
    case 'completed':
      return 'finishing';
    case 'failed':
      return 'failed';
    case 'deleted':
    case 'replaceFailed':
    case 'retrySent':
    case 'retried':
    case 'retryRefused':
    case 'signedOut':
    case 'waitOver':
      return null;
  }
}
