import type { Phase } from '@features/download/core/phase';
import { isFailed, isSettled, phaseLabel, phaseRank } from '@features/download/core/phase';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { trackWords } from '@features/download/core/trackWords';
import { strings } from '@generated/strings';

type BarItem = Pick<ShownDownload, 'phase' | 'title'>;

export interface BarDisplay {
  readonly phase: Phase;
  readonly heading: string;
}

function leastPhase(items: readonly BarItem[]): Phase {
  const least = items.reduce<Phase>(
    (lowest, { phase }) => (phaseRank(phase) < phaseRank(lowest) ? phase : lowest),
    'done',
  );
  if (least !== 'done') return least;
  return items.some(({ phase }) => isFailed(phase)) ? 'failed' : 'done';
}

function withFailed(summary: string, failed: number): string {
  return failed > 0 ? strings.download.bar.andFailed.title({ summary, count: failed }) : summary;
}

function headingOf(items: readonly BarItem[]): string {
  const [first, ...others] = items.filter(({ phase }) => !isSettled(phase));
  const failed = items.filter(({ phase }) => isFailed(phase)).length;
  if (first !== undefined && others.length === 0)
    return withFailed(trackWords(first.title).heading, failed);
  if (first !== undefined)
    return withFailed(strings.download.bar.many.title({ count: others.length + 1 }), failed);
  if (failed === items.length) return strings.download.bar.allFailed.title({ count: failed });
  return withFailed(strings.download.bar.done.title, failed);
}

export function barDisplayOf(items: readonly BarItem[]): BarDisplay | null {
  if (items.length === 0) return null;
  return { phase: leastPhase(items), heading: headingOf(items) };
}

export function spokenSummary({ phase, heading }: BarDisplay): string {
  if (isSettled(phase)) return heading;
  return strings.download.bar.summary.label({ heading, phase: phaseLabel(phase) });
}

export function openListLabel(display: BarDisplay): string {
  const summary = spokenSummary(display);
  const end = summary.endsWith('…') ? '' : '.';
  return `${summary}${end} ${strings.download.bar.open.hint}`;
}
