import type { DownloadEntry } from '@features/download/core/lifecycle';
import type { Phase } from '@features/download/core/phase';
import { IN_FLIGHT_PHASES, isSettled, phaseLabel, phaseRank } from '@features/download/core/phase';

const ORDERED_PHASES: readonly Phase[] = IN_FLIGHT_PHASES;

export interface BarDisplay {
  readonly phase: Phase;
  readonly activeIndex: number;
  readonly count: number;
  readonly heading: string;
  readonly label: string;
}

function aggregatePhase(items: readonly DownloadEntry[]): Phase {
  const [first, ...rest] = items.filter((entry) => entry.phase !== 'done');
  if (first === undefined) return 'done';
  return rest.reduce<Phase>(
    (lowest, entry) => (phaseRank(entry.phase) < phaseRank(lowest) ? entry.phase : lowest),
    first.phase,
  );
}

function settledHeading(failed: number, total: number): string {
  if (failed === total) return `${String(failed)} failed`;
  if (failed > 0) return `Done, ${String(failed)} failed`;
  return 'Done';
}

function runningHeading(running: readonly DownloadEntry[], failed: number): string {
  const first = running[0];
  const base =
    running.length === 1
      ? `Downloading "${first?.title ?? 'track'}"`
      : `Downloading ${String(running.length)} tracks`;
  return failed > 0 ? `${base}, ${String(failed)} failed` : base;
}

export function deriveBarDisplay(items: readonly DownloadEntry[]): BarDisplay {
  const phase = items.length === 0 ? 'finding' : aggregatePhase(items);
  const running = items.filter((entry) => !isSettled(entry.phase));
  const failed = items.filter((entry) => entry.phase === 'failed').length;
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
