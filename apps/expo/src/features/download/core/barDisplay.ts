import {
  aggregatePhase,
  isInFlight,
  type DownloadEntry,
  type DownloadPhase,
} from '@features/download/core/downloadStore';
import { ACQUISITION_PHASES } from '@features/download/core/stagePhase';

export interface BarDisplay {
  phase: DownloadPhase;
  activeIndex: number;
  count: number;
  heading: string;
}

function settledHeading(failed: number, total: number, failedSuffix: string): string {
  if (failed === total) return failedSuffix;
  if (failed > 0) return `Done, ${failedSuffix}`;
  return 'Done';
}

export function deriveBarDisplay(items: readonly DownloadEntry[]): BarDisplay {
  const phase = aggregatePhase(items) ?? 'finding';
  const inFlight = items.filter(isInFlight);
  const failed = items.filter((i) => i.phase === 'failed').length;
  const failedSuffix = failed > 0 ? `${failed} failed` : '';

  if (inFlight.length === 0 && items.length > 0) {
    const heading = settledHeading(failed, items.length, failedSuffix);
    return { phase, activeIndex: ACQUISITION_PHASES.length, count: items.length, heading };
  }

  const count = inFlight.length;
  const downloading =
    count === 1 ? `Downloading "${inFlight[0]?.title ?? 'track'}"` : `Downloading ${count} tracks`;
  const heading = failed > 0 ? `${downloading}, ${failedSuffix}` : downloading;
  return { phase, activeIndex: ACQUISITION_PHASES.indexOf(phase), count, heading };
}
