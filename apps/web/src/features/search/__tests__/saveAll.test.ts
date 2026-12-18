import type { NewTrack } from '@features/search/core/newTrack';
import { albumTrack, saveAllText, saveBounded, unsavedTracks } from '@features/search/core/saveAll';
import { hitOf } from '@testing/searchFakes';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

const ALBUM_YEAR = 2020;
const TRACK_YEAR = 2018;
const MANY = 9;
const LIMIT = 4;
const MOST_TICKS = 6;

const saveScript = fc.record({ fails: fc.boolean(), ticks: fc.nat({ max: MOST_TICKS }) });

async function ticks(count: number): Promise<void> {
  for (let tick = 0; tick < count; tick += 1) await Promise.resolve();
}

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

  it('for any list, runs at most four saves at once, saves each track once and counts every one', async () => {
    await fc.assert(
      fc.asyncProperty(fc.array(saveScript, { maxLength: 30 }), async (script) => {
        const tracks = script.map((_, index) =>
          albumTrack(hitOf({ title: `T${String(index)}` }), hitOf({ kind: 'album' })),
        );
        const asked: string[] = [];
        let active = 0;
        let peak = 0;

        const outcome = await saveBounded(tracks, async (track) => {
          const index = asked.length;
          asked.push(track.title);
          active += 1;
          peak = Math.max(peak, active);
          await ticks(script[index]?.ticks ?? 0);
          active -= 1;
          if (script[index]?.fails === true) throw new Error('down');
        });

        expect(peak).toBeLessThanOrEqual(LIMIT);
        expect(asked).toHaveLength(tracks.length);
        expect(new Set(asked)).toEqual(new Set(tracks.map((track) => track.title)));
        expect(outcome.saved + outcome.failed).toBe(tracks.length);
        expect(outcome.failed).toBe(script.filter((step) => step.fails).length);
      }),
    );
  });

  it('runs four saves at once when there are more than four', async () => {
    const tracks = Array.from({ length: MANY }, (_, index) =>
      albumTrack(hitOf({ title: `T${String(index)}` }), hitOf({ kind: 'album' })),
    );
    let active = 0;
    let peak = 0;

    await saveBounded(tracks, async () => {
      active += 1;
      peak = Math.max(peak, active);
      await ticks(1);
      active -= 1;
    });

    expect(peak).toBe(LIMIT);
  });

  it('counts nothing for an empty list', async () => {
    expect(await saveBounded([], () => Promise.resolve())).toEqual({ saved: 0, failed: 0 });
  });

  it('says how many were saved, and how many failed with a way forward', () => {
    expect(saveAllText({ saved: 3, failed: 0 })).toBe('Saved 3 to your library.');
    expect(saveAllText({ saved: 1, failed: 2 })).toBe(
      'Saved 1, but 2 could not be saved. Try again.',
    );
  });
});
