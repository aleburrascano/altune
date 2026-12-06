import { useMemo } from 'react';
import type { TrackId, TrackResponse } from '@shared/catalog';
import { findById, toTrackRow, type TrackRowData } from '@features/library/core/libraryRows';

const NO_TRACKS: readonly TrackResponse[] = [];

interface TrackRows {
  source: readonly TrackResponse[];
  rows: readonly TrackRowData[];
  find: (id: TrackId) => TrackResponse | undefined;
}

export function useTrackRows(tracks: readonly TrackResponse[] | undefined): TrackRows {
  const source = tracks ?? NO_TRACKS;
  const rows = useMemo(() => source.map(toTrackRow), [source]);
  return { source, rows, find: (id) => findById(source, id) };
}

export function forTrack<Args extends readonly unknown[]>(
  find: TrackRows['find'],
  act: (track: TrackResponse, ...args: Args) => void,
): (id: TrackId, ...args: Args) => void {
  return (id, ...args) => {
    const track = find(id);
    if (track !== undefined) act(track, ...args);
  };
}
