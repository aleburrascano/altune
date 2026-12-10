import { useRef, useState } from 'react';
import { countLabel } from '@shared/ui';
import { playablesOf } from '@features/library/core/display';
import { loadedItems } from '@features/library/core/queries';
import type { LibraryTrack, TrackPage } from '@features/library/core/types';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';

interface PagesResult {
  readonly isError: boolean;
  readonly hasNextPage: boolean;
  readonly data: { readonly pages: readonly TrackPage[] } | undefined;
}

interface PagedTracks {
  readonly hasNextPage: boolean;
  readonly data: { readonly pages: readonly TrackPage[] } | undefined;
  fetchNextPage: () => Promise<PagesResult>;
}

interface Everything {
  readonly tracks: readonly LibraryTrack[];
  readonly complete: boolean;
}

async function loadEverything(query: PagedTracks): Promise<Everything> {
  let tracks = loadedItems(query.data);
  let more = query.hasNextPage;
  while (more) {
    const next = await query.fetchNextPage();
    tracks = loadedItems(next.data);
    if (next.isError) return { tracks, complete: false };
    more = next.hasNextPage;
  }
  return { tracks, complete: true };
}

export interface PlayAll {
  readonly busy: boolean;
  readonly notice: string | null;
  playAll: () => void;
  shuffle: () => void;
}

export function usePlayAll(query: PagedTracks): PlayAll {
  const { playback } = useLibraryPorts();
  const running = useRef(false);
  const [busy, setBusy] = useState(false);
  const [notice, setNotice] = useState<string | null>(null);

  async function start(how: 'play' | 'shuffle'): Promise<void> {
    if (running.current) return;
    running.current = true;
    setBusy(true);
    setNotice(null);
    try {
      const everything = await loadEverything(query);
      const tracks = playablesOf(everything.tracks);
      const outcome = playback[how]({ kind: 'library', tracks });
      const partial = everything.complete
        ? null
        : `Couldn't load your whole library, so only ${countLabel(tracks.length, 'track')} loaded so far will play.`;
      setNotice(partial ?? outcome.notice);
    } finally {
      running.current = false;
      setBusy(false);
    }
  }

  return {
    busy,
    notice,
    playAll: () => {
      void start('play');
    },
    shuffle: () => {
      void start('shuffle');
    },
  };
}
