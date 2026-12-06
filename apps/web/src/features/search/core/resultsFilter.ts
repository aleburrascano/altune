import type { HitKind, HitSection } from '@features/search/core/hit';

export type ResultsFilter = 'all' | 'track' | 'album' | 'artist' | 'unreleased';

export interface FilterChip {
  readonly value: ResultsFilter;
  readonly label: string;
}

export const RESULT_FILTERS: readonly FilterChip[] = [
  { value: 'all', label: 'All' },
  { value: 'track', label: 'Tracks' },
  { value: 'album', label: 'Albums' },
  { value: 'artist', label: 'Artists' },
  { value: 'unreleased', label: 'Unreleased' },
];

export const SECTION_PREVIEW_COUNT = 5;

export const UNRELEASED_PREVIEW_COUNT = 3;

export function filterOfKind(kind: HitKind): ResultsFilter | null {
  return kind === 'other' ? null : kind;
}

export function seeAllOffered(section: HitSection): boolean {
  return (
    filterOfKind(section.kind) !== null &&
    (section.hasMore || section.items.length > SECTION_PREVIEW_COUNT)
  );
}
