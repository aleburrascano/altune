import type { UnreleasedTrack } from '@shared/catalog';
import { isAcquirable } from '@features/search/core/unreleasedTrack';

export type UnreleasedSort = 'popular' | 'best_quality' | 'most_versions' | 'newest';
export type UnreleasedWhere = 'all' | 'released' | 'unreleased';
export type UnreleasedWhat = 'all' | 'playable';

type NumberOf = (track: UnreleasedTrack) => number;

function releasedAtMillis(track: UnreleasedTrack): number {
  return Date.parse(track.release_date ?? '') || 0;
}

const DESCENDING_BY: Record<UnreleasedSort, NumberOf | null> = {
  popular: null,
  best_quality: (t) => t.quality_rank,
  most_versions: (t) => t.versions.length,
  newest: releasedAtMillis,
};

function matchesWhere(track: UnreleasedTrack, where: UnreleasedWhere): boolean {
  if (where === 'all') return true;
  return track.off_streaming === (where === 'released');
}

function matchesWhat(track: UnreleasedTrack, what: UnreleasedWhat): boolean {
  return what === 'all' || isAcquirable(track);
}

export function unreleasedView(
  items: readonly UnreleasedTrack[],
  sort: UnreleasedSort,
  where: UnreleasedWhere,
  what: UnreleasedWhat,
): UnreleasedTrack[] {
  const kept = items.filter((t) => matchesWhere(t, where) && matchesWhat(t, what));
  const numberOf = DESCENDING_BY[sort];
  return numberOf === null ? kept : kept.sort((a, b) => numberOf(b) - numberOf(a));
}
