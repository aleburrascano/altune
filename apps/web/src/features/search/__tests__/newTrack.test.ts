import { toNewTrack } from '@features/search/core/newTrack';
import { hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const FRACTIONAL = 215.9;
const MANY_SOURCES = 20;
const SOURCE_CAP = 16;

describe('what is sent to save a track', () => {
  it('whole seconds, at most 16 sources, none without an id', () => {
    const sources = Array.from({ length: MANY_SOURCES }, (_, index) => ({
      provider: 'deezer',
      externalId: String(index),
    }));

    const track = toNewTrack(
      hitOf({
        durationSeconds: FRACTIONAL,
        sources: [{ provider: 'x', externalId: '' }, ...sources],
      }),
    );

    expect(track.durationSeconds).toBe(Math.floor(FRACTIONAL));
    expect(track.sources).toHaveLength(SOURCE_CAP);
    expect(track.artist).toBe('Ada Artist');
  });

  it('sends no length when the result has none', () => {
    expect(toNewTrack(hitOf({ durationSeconds: null })).durationSeconds).toBeNull();
  });

  it('sends the guests by name, and every source that has an id', () => {
    const track = toNewTrack(
      hitOf({
        featuredArtists: [
          { name: 'Bo', role: 'featured' },
          { name: 'Cy', role: 'unknown' },
        ],
        sources: [
          { provider: 'deezer', externalId: '1' },
          { provider: 'itunes', externalId: '' },
          { provider: 'spotify', externalId: '3' },
        ],
      }),
    );

    expect(track.featuredArtists).toEqual(['Bo', 'Cy']);
    expect(track.sources).toEqual([
      { provider: 'deezer', externalId: '1' },
      { provider: 'spotify', externalId: '3' },
    ]);
  });

  it('sends an empty artist rather than null when the result has none', () => {
    expect(toNewTrack(hitOf({ subtitle: null })).artist).toBe('');
  });
});
