import { readdirSync } from 'node:fs';
import { resolve } from 'node:path';
import { barEntryOf, exactly, namedCases } from '@features/download/__tests__/sharedCases';
import type { BarDisplay } from '@features/download/core/barDisplay';
import { barDisplayOf, spokenSummary } from '@features/download/core/barDisplay';
import type { Phase } from '@features/download/core/phase';
import { phaseLabel, phaseRank } from '@features/download/core/phase';
import { listOf } from '@shared/apiClient';
import { describe, expect, it } from 'vitest';

describe('the shared download case files', () => {
  it('are exactly the ones a web test loads, so a new file fails until a test runs it', () => {
    const directory = resolve(process.cwd(), '../../spec/cases/download');
    const files = readdirSync(directory).filter((file) => file.endsWith('.json'));

    expect(files.sort()).toEqual([
      'bar-display.json',
      'frames.json',
      'lifecycle.json',
      'signals.json',
      'stream.json',
    ]);
  });
});

function displayed(items: Parameters<typeof barDisplayOf>[0]): BarDisplay {
  const display = barDisplayOf(items);
  if (display === null) throw new Error('nothing is displayed for no songs');
  return display;
}

function caseDisplay(items: Parameters<typeof barDisplayOf>[0]) {
  const { phase, heading } = displayed(items);
  return { phase, heading, activeIndex: phaseRank(phase), label: phaseLabel(phase) };
}

describe('barDisplayOf: the cases shared with the Swift app, whose count the heading says', () => {
  const shapes = [['name', 'entries', 'expect']];
  const answer = ['phase', 'activeIndex', 'count', 'heading', 'label'];

  it.each(namedCases('bar-display.json', { shapes }))('%s', (_name, test) => {
    const items = listOf(test.entries, 'entries', barEntryOf);

    expect(exactly(test.expect, 'expect', answer)).toMatchObject(caseDisplay(items));
  });
});

function entry(trackId: string, phase: Phase, title: string | null = 'Song') {
  return { trackId, phase, title, artist: null };
}

describe('barDisplayOf', () => {
  it('displays nothing for no songs', () => {
    expect(barDisplayOf([])).toBeNull();
  });

  it('names the single track that is downloading', () => {
    const display = caseDisplay([entry('a', 'downloading', 'Midnight City')]);

    expect(display).toMatchObject({
      phase: 'downloading',
      activeIndex: 1,
      heading: 'Downloading "Midnight City"',
      label: 'Downloading…',
    });
  });

  it('falls back to a generic name while the title is not known', () => {
    expect(caseDisplay([entry('a', 'finding', null)]).heading).toBe('Downloading "song"');
  });

  it('counts only running tracks and shows the least advanced phase', () => {
    const display = caseDisplay([
      entry('a', 'finishing'),
      entry('b', 'finding'),
      entry('c', 'done'),
    ]);

    expect(display).toMatchObject({ phase: 'finding', heading: 'Downloading 2 songs' });
  });

  it('says how many failed while others still run', () => {
    const display = caseDisplay([entry('a', 'failed'), entry('b', 'downloading')]);

    expect(display.heading).toBe('Downloading "Song", 1 failed');
    expect(display.phase).toBe('downloading');
  });

  it('reads Done when everything finished, with every segment filled', () => {
    const display = caseDisplay([entry('a', 'done'), entry('b', 'done')]);

    expect(display).toMatchObject({ phase: 'done', heading: 'Done', activeIndex: 3 });
  });

  it('reads Done with the failures counted when a settled batch had one', () => {
    const display = caseDisplay([entry('a', 'done'), entry('b', 'failed')]);

    expect(display.heading).toBe('Done, 1 failed');
  });

  it('reads only the failure when every track failed', () => {
    expect(caseDisplay([entry('a', 'failed')])).toMatchObject({
      heading: '1 failed',
      phase: 'failed',
      label: 'Failed',
    });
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
});
