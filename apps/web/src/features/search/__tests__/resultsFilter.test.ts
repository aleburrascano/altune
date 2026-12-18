import type { HitSection } from '@features/search/core/resultPage';
import {
  filterOfKind,
  RESULT_FILTERS,
  SECTION_PREVIEW_COUNT,
  seeAllOffered,
} from '@features/search/core/resultsFilter';
import { hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

interface SectionSpec extends Partial<HitSection> {
  readonly count: number;
}

function sectionOf(overrides: SectionSpec): HitSection {
  const { count, ...rest } = overrides;
  const items = Array.from({ length: count }, (_, index) =>
    hitOf({ identityKey: `k${String(index)}` }),
  );
  return { kind: 'track', hasMore: false, items, ...rest };
}

describe('the filter chips', () => {
  it('offers all, songs, albums, artists and unreleased, in that order', () => {
    expect(RESULT_FILTERS.map((chip) => chip.value)).toEqual([
      'all',
      'track',
      'album',
      'artist',
      'unreleased',
    ]);
  });
});

describe('the filter a kind of result opens', () => {
  it('opens its own filter for a track, an album or an artist', () => {
    expect(filterOfKind('track')).toBe('track');
    expect(filterOfKind('album')).toBe('album');
    expect(filterOfKind('artist')).toBe('artist');
  });

  it('has no filter for a playlist or a kind it does not know', () => {
    expect(filterOfKind('playlist')).toBeNull();
    expect(filterOfKind('other')).toBeNull();
  });
});

describe('See all', () => {
  it('is not offered when the preview shows every item', () => {
    expect(seeAllOffered(sectionOf({ count: SECTION_PREVIEW_COUNT }))).toBe(false);
  });

  it('is offered when there is one item more than the preview', () => {
    expect(seeAllOffered(sectionOf({ count: SECTION_PREVIEW_COUNT + 1 }))).toBe(true);
  });

  it('is offered when the server has more, even with a full preview', () => {
    expect(seeAllOffered(sectionOf({ count: SECTION_PREVIEW_COUNT, hasMore: true }))).toBe(true);
  });

  it('is never offered for a kind with no filter', () => {
    expect(seeAllOffered(sectionOf({ kind: 'playlist', count: SECTION_PREVIEW_COUNT + 1 }))).toBe(
      false,
    );
    expect(seeAllOffered(sectionOf({ kind: 'other', count: 1, hasMore: true }))).toBe(false);
  });
});
