import { allSelected, allToggled, selectedTracks, toggled } from '@features/library/core/selection';
import type { LibraryTrack } from '@features/library/core/types';
import { useState } from 'react';

export interface Selection {
  readonly selecting: boolean;
  readonly chosen: readonly LibraryTrack[];
  readonly everything: boolean;
  isChosen: (track: LibraryTrack) => boolean;
  begin: () => void;
  toggle: (track: LibraryTrack) => void;
  toggleAll: () => void;
  keepOnly: (tracks: readonly LibraryTrack[]) => void;
  cancel: () => void;
}

export function useSelection(tracks: readonly LibraryTrack[]): Selection {
  const [selecting, setSelecting] = useState(false);
  const [ids, setIds] = useState<readonly string[]>([]);
  return {
    selecting,
    chosen: selectedTracks(ids, tracks),
    everything: allSelected(ids, tracks),
    isChosen: (track) => ids.includes(track.id),
    begin: () => {
      setSelecting(true);
    },
    toggle: (track) => {
      setIds((current) => toggled(current, track.id));
    },
    toggleAll: () => {
      setIds((current) => allToggled(current, tracks));
    },
    keepOnly: (kept) => {
      setIds(kept.map((track) => track.id));
    },
    cancel: () => {
      setSelecting(false);
      setIds([]);
    },
  };
}
