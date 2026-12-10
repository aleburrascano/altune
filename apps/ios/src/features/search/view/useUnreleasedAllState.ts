import { useState } from 'react';

import type { DiscoveryResult, UnreleasedTrack } from '@shared/catalog';
import {
  unreleasedView,
  type UnreleasedSort,
  type UnreleasedWhat,
  type UnreleasedWhere,
} from '@features/search/core/unreleasedView';
import type { ChipGroup } from '@features/search/view/DiscographySections';
import { useUnreleasedTracks } from '@features/search/view/useUnreleasedTracks';
import { toUnreleasedRows, type UnreleasedRowModel } from '@features/search/view/unreleasedRows';

const WHERES: readonly UnreleasedWhere[] = ['all', 'released', 'unreleased'];

export function isWhere(value: string | undefined): value is UnreleasedWhere {
  return WHERES.some((where) => where === value);
}

export function isWhat(value: string): value is UnreleasedWhat {
  return value === 'all' || value === 'playable';
}

function railFirstChipWhere(tracks: readonly UnreleasedTrack[]): UnreleasedWhere {
  return tracks.some((t) => t.off_streaming) ? 'released' : 'unreleased';
}

function initialWhereFor(
  tracks: readonly UnreleasedTrack[],
  where: string | undefined,
): UnreleasedWhere {
  return isWhere(where) ? where : railFirstChipWhere(tracks);
}

function whereGroups(tracks: readonly UnreleasedTrack[]): ChipGroup[] {
  const released = unreleasedView(tracks, 'popular', 'released', 'all').length;
  return [
    { type: 'released', label: 'Released', count: released },
    { type: 'unreleased', label: 'Unreleased', count: tracks.length - released },
  ];
}

function whatGroups(tracks: readonly UnreleasedTrack[], where: UnreleasedWhere): ChipGroup[] {
  const inWhere = unreleasedView(tracks, 'popular', where, 'all');
  const playable = unreleasedView(tracks, 'popular', where, 'playable');
  return [
    { type: 'all', label: 'All', count: inWhere.length },
    { type: 'playable', label: 'Playable', count: playable.length },
  ];
}

export interface UnreleasedAllState {
  rows: readonly UnreleasedRowModel[];
  hasTracks: boolean;
  isLoading: boolean;
  isPending: boolean;
  isFailed: boolean;
  retry: () => void;
  sort: UnreleasedSort;
  setSort: (sort: UnreleasedSort) => void;
  where: UnreleasedWhere;
  setWhere: (where: UnreleasedWhere) => void;
  what: UnreleasedWhat;
  setWhat: (what: UnreleasedWhat) => void;
  whereGroups: readonly ChipGroup[];
  whatGroups: readonly ChipGroup[];
}

export function useUnreleasedAllState(
  artist: DiscoveryResult,
  initialWhere: string | undefined,
  query: string,
): UnreleasedAllState {
  const full = useUnreleasedTracks(artist);
  const state = useUnreleasedTracks(artist, query);
  const { tracks } = state;
  const [sort, setSort] = useState<UnreleasedSort>('popular');
  const [pickedWhere, setWhere] = useState<UnreleasedWhere | null>(null);
  const [what, setWhat] = useState<UnreleasedWhat>('all');
  const where = pickedWhere ?? initialWhereFor(full.tracks, initialWhere);
  return {
    rows: toUnreleasedRows(unreleasedView(tracks, sort, where, what), artist),
    hasTracks: tracks.length > 0,
    isLoading: state.isLoading,
    isPending: state.isPending,
    isFailed: state.isFailed,
    retry: state.retry,
    sort,
    setSort,
    where,
    setWhere,
    what,
    setWhat,
    whereGroups: whereGroups(tracks),
    whatGroups: whatGroups(tracks, where),
  };
}
