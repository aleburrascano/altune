import type { Hit } from '@features/search/core/hit';

export interface DiscSection {
  readonly disc: number | null;
  readonly items: readonly Hit[];
}

export function discSections(tracks: readonly Hit[]): readonly DiscSection[] {
  const discs = new Set(tracks.map((track) => track.details.discNumber));
  if (discs.size <= 1) return [{ disc: null, items: tracks }];
  const starts = tracks
    .map((_track, index) => index)
    .filter(
      (index) =>
        index === 0 || tracks[index - 1]?.details.discNumber !== tracks[index]?.details.discNumber,
    );
  return starts.map((start, nth) => ({
    disc: tracks[start]?.details.discNumber ?? null,
    items: tracks.slice(start, starts[nth + 1] ?? tracks.length),
  }));
}
