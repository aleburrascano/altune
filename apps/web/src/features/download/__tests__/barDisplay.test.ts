import { barEntryOf, exactly, namedCases } from '@features/download/__tests__/sharedCases';
import type { BarDisplay } from '@features/download/core/barDisplay';
import {
  barDisplayOf,
  headingText,
  openListLabel,
  spokenSummary,
} from '@features/download/core/barDisplay';
import type { Phase } from '@features/download/core/phase';
import { phaseLabel, phaseRank } from '@features/download/core/phase';
import { listOf } from '@shared/apiClient';
import { describe, expect, it } from 'vitest';

function displayed(...given: Parameters<typeof barDisplayOf>): BarDisplay {
  const display = barDisplayOf(...given);
  if (display === null) throw new Error('nothing is displayed for no songs');
  return display;
}

function caseDisplay(...given: Parameters<typeof barDisplayOf>) {
  const display = displayed(...given);
  const { phase } = display;
  return {
    phase,
    heading: headingText(display),
    activeIndex: phaseRank(phase),
    label: phaseLabel(phase),
  };
}

describe('what the bar says: the cases shared with the Swift app', () => {
  const shapes = [['name', 'entries', 'expect']];
  const answer = ['phase', 'activeIndex', 'heading', 'label'];

  it.each(namedCases('bar-display.json', { shapes }))('%s', (_name, test) => {
    const items = listOf(test.entries, 'entries', barEntryOf);

    expect(caseDisplay(items)).toEqual(exactly(test.expect, 'expect', answer));
  });

  const part = namedCases('bar-display.json', { key: 'partCases', shapes });

  it.each(part)('of a list that is a part: %s', (_name, test) => {
    const items = listOf(test.entries, 'entries', barEntryOf);

    expect(caseDisplay(items, 'part')).toEqual(exactly(test.expect, 'expect', answer));
  });
});

function entry(trackId: string, phase: Phase, title: string | null = 'Song') {
  return { trackId, phase, title, artist: null };
}

describe('what the bar says', () => {
  it('displays nothing for no songs', () => {
    expect(barDisplayOf([])).toBeNull();
  });
});

describe('the summary a screen reader speaks', () => {
  it.each([
    ['a running song', [entry('a', 'downloading')], 'Downloading "Song". Downloading…'],
    [
      'a running song beside a failed one',
      [entry('a', 'finding'), entry('b', 'failed')],
      'Downloading "Song", 1 failed. Finding source…',
    ],
    ['finished songs', [entry('a', 'done')], 'Done'],
    ['a failed song', [entry('a', 'failed')], '1 failed'],
    ['a retry that waits', [entry('a', 'retrying')], '1 failed'],
    ['finished and failed songs', [entry('a', 'done'), entry('b', 'failed')], 'Done, 1 failed'],
  ])('says each thing once for %s', (_what, items, words) => {
    expect(spokenSummary(displayed(items))).toBe(words);
  });

  it.each([
    [
      'a step that ends in an ellipsis',
      [entry('a', 'finding')],
      'Downloading "Song". Finding source… Open the downloads list.',
    ],
    ['a summary with no mark at its end', [entry('a', 'done')], 'Done. Open the downloads list.'],
  ])('ends once before the instruction to open the list, after %s', (_what, items, words) => {
    expect(openListLabel(displayed(items))).toBe(words);
  });
});
