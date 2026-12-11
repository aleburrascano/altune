import type { NewTrack } from '@features/search/core/newTrack';
import { albumTrack, saveAllText, saveBounded, unsavedTracks } from '@features/search/core/saveAll';
import { hitOf } from '@testing/searchFakes';
import { describe, expect, it } from 'vitest';

const ALBUM_YEAR = 2020;
const TRACK_YEAR = 2018;
const MANY = 9;
const LIMIT = 4;

describe('save all', () => {
  it('picks the tracks the server did not mark as owned', () => {
    const owned = hitOf({ title: 'Owned', ownedTrackId: 'l1', ownedStatus: 'ready' });
    const free = hitOf({ title: 'Free' });
    const album = hitOf({ kind: 'album', title: 'Not a track' });

    expect(unsavedTracks([owned, free, album]).map((hit) => hit.title)).toEqual(['Free']);
  });

  it('falls back to the album year for a track without one', () => {
    const album = hitOf({ kind: 'album', year: ALBUM_YEAR });

    expect(albumTrack(hitOf({ year: null }), album).year).toBe(ALBUM_YEAR);
    expect(albumTrack(hitOf({ year: TRACK_YEAR }), album).year).toBe(TRACK_YEAR);
  });

  it('falls back to the album for a missing album name and cover', () => {
    const album = hitOf({ kind: 'album', title: 'Dawn', imageUrl: 'https://img.example/dawn.jpg' });

    expect(albumTrack(hitOf({ album: null, imageUrl: null }), album)).toMatchObject({
      album: 'Dawn',
      artworkUrl: 'https://img.example/dawn.jpg',
    });
    expect(
      albumTrack(hitOf({ album: 'Own', imageUrl: 'https://img.example/own.jpg' }), album),
    ).toMatchObject({
      album: 'Own',
      artworkUrl: 'https://img.example/own.jpg',
    });
  });

  it('never runs more than four saves at once, and counts failures', async () => {
    const tracks: NewTrack[] = Array.from({ length: MANY }, (_, index) =>
      albumTrack(hitOf({ title: `T${String(index)}` }), hitOf({ kind: 'album' })),
    );
    let active = 0;
    let peak = 0;

    const outcome = await saveBounded(tracks, async (track) => {
      active += 1;
      peak = Math.max(peak, active);
      await Promise.resolve();
      active -= 1;
      if (track.title === 'T3') throw new Error('down');
    });

    expect(peak).toBeLessThanOrEqual(LIMIT);
    expect(outcome).toEqual({ saved: MANY - 1, failed: 1 });
  });

  it('words the outcome', () => {
    expect(saveAllText({ saved: 3, failed: 0 })).toBe('Saved 3 to your library.');
    expect(saveAllText({ saved: 1, failed: 2 })).toBe(
      'Saved 1, but 2 could not be saved. Try again.',
    );
  });
});
