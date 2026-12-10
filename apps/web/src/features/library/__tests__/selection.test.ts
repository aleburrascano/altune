import { describe, expect, it } from 'vitest';
import { allSelected, allToggled, selectedTracks, toggled } from '@features/library/core/selection';
import { trackOf } from '@testing/libraryFakes';

const TRACKS = [trackOf({ id: 'a' }), trackOf({ id: 'b' }), trackOf({ id: 'c' })];

describe('the track selection', () => {
  it('toggles one id in and out', () => {
    expect(toggled(['a'], 'b')).toEqual(['a', 'b']);
    expect(toggled(['a', 'b'], 'a')).toEqual(['b']);
  });

  it('keeps only tracks that are still listed, in list order', () => {
    expect(selectedTracks(['c', 'gone', 'a'], TRACKS).map((track) => track.id)).toEqual(['a', 'c']);
  });

  it('selects all, then clears when all are selected', () => {
    expect(allToggled(['a'], TRACKS)).toEqual(['a', 'b', 'c']);
    expect(allToggled(['a', 'b', 'c'], TRACKS)).toEqual([]);
  });

  it('is never all selected for an empty list', () => {
    expect(allSelected([], [])).toBe(false);
    expect(allSelected(['a', 'b', 'c'], TRACKS)).toBe(true);
    expect(allSelected(['a'], TRACKS)).toBe(false);
  });
});
