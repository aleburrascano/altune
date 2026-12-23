import type { Phase } from '@features/download/core/phase';
import { isFailed, isSettled, phaseLabel, phaseRank } from '@features/download/core/phase';
import type { ShownDownload } from '@features/download/core/shownDownloads';
import { trackWords } from '@features/download/core/trackWords';
import { strings } from '@generated/strings';

type BarItem = Pick<ShownDownload, 'phase' | 'title'>;

export interface BarDisplay {
  readonly phase: Phase;
  readonly summary: string;
  readonly alsoFailed: number;
}

function leastPhase(items: readonly BarItem[]): Phase {
  const least = items.reduce<Phase>(
    (lowest, { phase }) => (phaseRank(phase) < phaseRank(lowest) ? phase : lowest),
    'done',
  );
  if (least !== 'done') return least;
  return items.some(({ phase }) => isFailed(phase)) ? 'failed' : 'done';
}

type Listed = 'whole' | 'part';

function summaryOf(items: readonly BarItem[], listed: Listed): string {
  const [first, ...others] = items.filter(({ phase }) => !isSettled(phase));
  if (first === undefined) return strings.download.bar.done.title;
  if (others.length === 0) return trackWords(first.title).heading;
  const count = others.length + 1;
  return listed === 'part'
    ? strings.download.bar.atLeast.title({ count })
    : strings.download.bar.many.title({ count });
}

export function failedText(count: number): string {
  return strings.download.bar.allFailed.title({ count });
}

export function barDisplayOf(
  items: readonly BarItem[],
  listed: Listed = 'whole',
): BarDisplay | null {
  if (items.length === 0) return null;
  const phase = leastPhase(items);
  const failed = items.filter((item) => isFailed(item.phase)).length;
  if (failed === items.length) return { phase, summary: failedText(failed), alsoFailed: 0 };
  return { phase, summary: summaryOf(items, listed), alsoFailed: failed };
}

export function headingText({ summary, alsoFailed }: BarDisplay): string {
  return alsoFailed > 0
    ? strings.download.bar.andFailed.title({ summary, count: alsoFailed })
    : summary;
}

export function spokenSummary(display: BarDisplay): string {
  const { phase } = display;
  const heading = headingText(display);
  if (isSettled(phase)) return heading;
  return strings.download.bar.summary.label({ heading, phase: phaseLabel(phase) });
}

export function openListLabel(display: BarDisplay): string {
  const summary = spokenSummary(display);
  const end = summary.endsWith('…') ? '' : '.';
  return `${summary}${end} ${strings.download.bar.open.hint}`;
}
