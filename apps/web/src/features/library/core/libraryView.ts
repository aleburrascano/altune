import { strings } from '@generated/strings';

export type LibraryChip = 'playlists' | 'tracks' | 'albums' | 'artists';

export type LibrarySort = 'recent' | 'az' | 'year';

export interface SortOption {
  readonly sort: LibrarySort;
  readonly label: string;
}

export interface LibraryParams {
  readonly chip: LibraryChip;
  readonly sort: LibrarySort;
  readonly q: string;
}

export const LIBRARY_CHIPS: readonly { readonly chip: LibraryChip; readonly label: string }[] = [
  { chip: 'playlists', label: strings.library.chip.playlists.title },
  { chip: 'tracks', label: strings.library.chip.tracks.title },
  { chip: 'albums', label: strings.library.chip.albums.title },
  { chip: 'artists', label: strings.library.chip.artists.title },
];

const RECENT: SortOption = { sort: 'recent', label: strings.library.sort.recent.title };
const AZ: SortOption = { sort: 'az', label: strings.library.sort.alphabetical.title };
const YEAR: SortOption = { sort: 'year', label: strings.library.sort.year.title };

const RECENT_OR_AZ: readonly SortOption[] = [RECENT, AZ];
const RECENT_AZ_OR_YEAR: readonly SortOption[] = [RECENT, AZ, YEAR];

const CHIP_VALUES: readonly LibraryChip[] = LIBRARY_CHIPS.map((entry) => entry.chip);
const DEFAULT_CHIP: LibraryChip = 'playlists';

export const CHIP_PARAM = 'view';
const SORT_PARAM = 'sort';
const QUERY_PARAM = 'q';

export const MIN_QUERY_LENGTH = 2;
export const MAX_QUERY_LENGTH = 100;

export function sortOptionsOf(chip: LibraryChip): readonly SortOption[] {
  switch (chip) {
    case 'playlists':
    case 'artists':
      return RECENT_OR_AZ;
    case 'tracks':
    case 'albums':
      return RECENT_AZ_OR_YEAR;
  }
}

export function defaultSortOf(chip: LibraryChip): LibrarySort {
  return chip === 'albums' || chip === 'artists' ? 'az' : 'recent';
}

export function searchableText(raw: string): string {
  const trimmed = raw.trim();
  return trimmed.length < MIN_QUERY_LENGTH ? '' : trimmed.slice(0, MAX_QUERY_LENGTH);
}

function knownOr<T extends string>(value: string | null, allowed: readonly T[], fallback: T): T {
  return allowed.find((candidate) => candidate === value) ?? fallback;
}

export function paramsOf(search: URLSearchParams): LibraryParams {
  const chip = knownOr(search.get(CHIP_PARAM), CHIP_VALUES, DEFAULT_CHIP);
  const allowed = sortOptionsOf(chip).map((option) => option.sort);
  const sort = knownOr(search.get(SORT_PARAM), allowed, defaultSortOf(chip));
  return { chip, sort, q: searchableText(search.get(QUERY_PARAM) ?? '') };
}

export function searchOf(params: LibraryParams): URLSearchParams {
  const search = new URLSearchParams();
  if (params.chip !== DEFAULT_CHIP) search.set(CHIP_PARAM, params.chip);
  if (params.sort !== defaultSortOf(params.chip)) search.set(SORT_PARAM, params.sort);
  if (params.q !== '') search.set(QUERY_PARAM, params.q);
  return search;
}
