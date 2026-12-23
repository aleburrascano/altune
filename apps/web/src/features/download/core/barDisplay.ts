import type { Phase } from '@features/download/core/phase';
import {
  IN_FLIGHT_PHASES,
  isFailed,
  isSettled,
  phaseLabel,
  phaseRank,
} from '@features/download/core/phase';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { strings } from '@generated/strings';

const ORDERED_PHASES: readonly Phase[] = IN_FLIGHT_PHASES;

type BarItem = Pick<ShownDownload, 'phase' | 'title'>;

export interface BarDisplay {
  readonly phase: Phase;
  readonly activeIndex: number;
  readonly count: number;
  readonly heading: string;
  readonly label: string;
}

function aggregatePhase(items: readonly BarItem[]): Phase {
  const [first, ...rest] = items.filter((entry) => entry.phase !== 'done');
  if (first === undefined) return 'done';
  const least = rest.reduce<Phase>(
    (lowest, entry) => (phaseRank(entry.phase) < phaseRank(lowest) ? entry.phase : lowest),
    first.phase,
  );
  return isFailed(least) ? 'failed' : least;
}

function settledHeading(failed: number, total: number): string {
  if (failed === total) return strings.download.bar.allFailed.title({ count: failed });
  const done = strings.download.bar.done.title;
  if (failed > 0) return strings.download.bar.andFailed.title({ summary: done, count: failed });
  return done;
}

function nameOf(first: BarItem | undefined): string {
  const title = first?.title ?? null;
  return title === null
    ? strings.download.bar.unnamed.title
    : strings.download.bar.one.title({ title });
}

function runningHeading(running: readonly BarItem[], failed: number): string {
  const base =
    running.length === 1
      ? nameOf(running[0])
      : strings.download.bar.many.title({ count: running.length });
  return failed > 0 ? strings.download.bar.andFailed.title({ summary: base, count: failed }) : base;
}

export function spokenSummary({ phase, heading, label }: BarDisplay): string {
  if (isSettled(phase)) return heading;
  return strings.download.bar.summary.label({ heading, phase: label });
}

export function deriveBarDisplay(items: readonly BarItem[]): BarDisplay {
  const phase = items.length === 0 ? 'finding' : aggregatePhase(items);
  const running = items.filter((entry) => !isSettled(entry.phase));
  const failed = items.filter((entry) => isFailed(entry.phase)).length;
  const label = phaseLabel(phase);
  if (running.length === 0 && items.length > 0) {
    const heading = settledHeading(failed, items.length);
    return { phase, activeIndex: IN_FLIGHT_PHASES.length, count: items.length, heading, label };
  }
  const activeIndex = ORDERED_PHASES.indexOf(phase);
  return {
    phase,
    activeIndex,
    count: running.length,
    heading: runningHeading(running, failed),
    label,
  };
}
