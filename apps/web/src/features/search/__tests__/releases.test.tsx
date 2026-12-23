import type { Hit } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import { discSections } from '@features/search/core/releases';
import { hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

function titlesOf(hits: readonly Hit[]): readonly string[] {
  return hits.map((hit) => hit.title);
}

const SECOND_DISC = 2;

function onDisc(title: string, discNumber: number | null): Hit {
  return hitOf({ title, details: { ...NO_DETAILS, discNumber } });
}

describe('the disc sections of an album', () => {
  it('is one list with no disc heading when every track is on the same disc', () => {
    const tracks = [onDisc('A', SECOND_DISC), onDisc('B', SECOND_DISC)];

    expect(discSections(tracks)).toEqual([{ disc: null, items: tracks }]);
  });

  it('is one list for no tracks', () => {
    expect(discSections([])).toEqual([{ disc: null, items: [] }]);
  });

  it('groups by disc in the server order when there are two discs', () => {
    const sections = discSections([onDisc('A', 1), onDisc('B', 1), onDisc('C', SECOND_DISC)]);

    expect(sections.map((section) => [section.disc, titlesOf(section.items)])).toEqual([
      [1, ['A', 'B']],
      [SECOND_DISC, ['C']],
    ]);
  });
});
