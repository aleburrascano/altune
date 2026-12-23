import { readdirSync } from 'node:fs';
import { resolve } from 'node:path';
import { barEntryOf, namedCases } from '@features/download/__tests__/sharedCases';
import { deriveBarDisplay, spokenSummary } from '@features/download/core/barDisplay';
import type { DownloadEntry } from '@features/download/core/lifecycle';
import { fieldsOf, listOf } from '@shared/apiClient';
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

describe('deriveBarDisplay: the cases shared with the Swift app', () => {
  it.each(namedCases('bar-display.json'))('%s', (_name, test) => {
    const items = listOf(test.entries, 'entries', barEntryOf);

    expect(deriveBarDisplay(items)).toEqual(fieldsOf(test.expect, 'expect'));
  });
});

function entry(
  trackId: string,
  phase: DownloadEntry['phase'],
  title: string | null = 'Song',
): DownloadEntry {
  return { trackId, phase, title, artist: null };
}

describe('deriveBarDisplay', () => {
  it('names the single track that is downloading', () => {
    const display = deriveBarDisplay([entry('a', 'downloading', 'Midnight City')]);

    expect(display).toMatchObject({
      phase: 'downloading',
      activeIndex: 1,
      count: 1,
      heading: 'Downloading "Midnight City"',
      label: 'Downloading…',
    });
  });

  it('falls back to a generic name while the title is not known', () => {
    expect(deriveBarDisplay([entry('a', 'finding', null)]).heading).toBe('Downloading "song"');
  });

  it('counts only running tracks and shows the least advanced phase', () => {
    const display = deriveBarDisplay([
      entry('a', 'finishing'),
      entry('b', 'finding'),
      entry('c', 'done'),
    ]);

    expect(display).toMatchObject({ phase: 'finding', count: 2, heading: 'Downloading 2 songs' });
  });

  it('says how many failed while others still run', () => {
    const display = deriveBarDisplay([entry('a', 'failed'), entry('b', 'downloading')]);

    expect(display.heading).toBe('Downloading "Song", 1 failed');
    expect(display.phase).toBe('downloading');
  });

  it('reads Done when everything finished, with every segment filled', () => {
    const display = deriveBarDisplay([entry('a', 'done'), entry('b', 'done')]);

    expect(display).toMatchObject({ phase: 'done', heading: 'Done', activeIndex: 3 });
  });

  it('reads Done with the failures counted when a settled batch had one', () => {
    const display = deriveBarDisplay([entry('a', 'done'), entry('b', 'failed')]);

    expect(display.heading).toBe('Done, 1 failed');
  });

  it('reads only the failure when every track failed', () => {
    expect(deriveBarDisplay([entry('a', 'failed')])).toMatchObject({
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
    expect(spokenSummary(deriveBarDisplay(items))).toBe(words);
  });
});
