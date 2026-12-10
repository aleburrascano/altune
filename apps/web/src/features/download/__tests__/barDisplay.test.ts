import { readdirSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
import { deriveBarDisplay } from '@features/download/core/barDisplay';
import type { DownloadEntry } from '@features/download/core/lifecycle';
import { fieldsOf, listOf } from '@shared/apiClient';
import { barEntryOf, namedCases } from '@features/download/__tests__/sharedCases';

describe('the shared download case files', () => {
  it('are exactly the ones a web test loads, so a new file fails until a test runs it', () => {
    const directory = resolve(process.cwd(), '../../packages/test-cases/download');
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
    const items = listOf(test['entries'], 'entries', barEntryOf);

    expect(deriveBarDisplay(items)).toEqual(fieldsOf(test['expect'], 'expect'));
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
    expect(deriveBarDisplay([entry('a', 'finding', null)]).heading).toBe('Downloading "track"');
  });

  it('counts only running tracks and shows the least advanced phase', () => {
    const display = deriveBarDisplay([
      entry('a', 'finishing'),
      entry('b', 'finding'),
      entry('c', 'done'),
    ]);

    expect(display).toMatchObject({ phase: 'finding', count: 2, heading: 'Downloading 2 tracks' });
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
