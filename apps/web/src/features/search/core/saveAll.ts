import { strings } from '@generated/strings';
import type { Hit } from '@features/search/core/hit';
import type { NewTrack } from '@features/search/core/newTrack';
import { toNewTrack } from '@features/search/core/newTrack';

const SAVE_ALL_CONCURRENCY = 4;

export interface SaveAllOutcome {
  readonly saved: number;
  readonly failed: number;
}

export function unsavedTracks(tracks: readonly Hit[]): readonly Hit[] {
  return tracks.filter((track) => track.kind === 'track' && track.ownedStatus === null);
}

export function albumTrack(track: Hit, album: Hit): NewTrack {
  return toNewTrack({
    ...track,
    album: track.album ?? album.title,
    imageUrl: track.imageUrl ?? album.imageUrl,
    year: track.year ?? album.year,
  });
}

export async function saveBounded(
  tracks: readonly NewTrack[],
  save: (track: NewTrack) => Promise<unknown>,
): Promise<SaveAllOutcome> {
  let next = 0;
  let saved = 0;
  async function worker(): Promise<void> {
    for (let track = tracks[next]; track !== undefined; track = tracks[next]) {
      next += 1;
      const done = await save(track).then(
        () => true,
        () => false,
      );
      if (done) saved += 1;
    }
  }
  await Promise.all(Array.from({ length: Math.min(SAVE_ALL_CONCURRENCY, tracks.length) }, worker));
  return { saved, failed: tracks.length - saved };
}

export function saveAllText(outcome: SaveAllOutcome): string {
  if (outcome.failed === 0) return strings.search.album.saved.status({ count: outcome.saved });
  return `Saved ${String(outcome.saved)}, but ${String(outcome.failed)} could not be saved. Try again.`;
}
