import type { Hit, RecordType } from '@features/search/core/hit';

export type ReleaseGroup = 'albums' | 'singles' | 'compilations';

export interface ReleaseSection {
  readonly group: ReleaseGroup;
  readonly items: readonly Hit[];
}

const GROUPS: readonly ReleaseGroup[] = ['albums', 'singles', 'compilations'];

function releaseGroupOf(recordType: RecordType): ReleaseGroup {
  switch (recordType) {
    case 'album':
    case 'unknown':
      return 'albums';
    case 'single':
    case 'ep':
      return 'singles';
    case 'compilation':
      return 'compilations';
  }
}

export function releaseSections(releases: readonly Hit[]): readonly ReleaseSection[] {
  return GROUPS.map((group) => ({
    group,
    items: releases.filter((hit) => releaseGroupOf(hit.recordType) === group),
  })).filter((section) => section.items.length > 0);
}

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
