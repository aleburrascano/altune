import type { LibraryQueueControls } from '@features/library/core/queueTypes';
import {
  type TrackId,
  type TrackResponse,
  type PlaybackState,
  playingLibraryTrackId,
  buildPlayableQueue,
} from '@shared/catalog';
import { createElement, useRef, useState } from 'react';
import type { MenuAnchor } from '@shared/ui';
import { libraryFailureAlert, type ShowFailure } from '@features/library/core/errors';
import { useLibraryTracks } from '@features/library/view/library/useTracks';
import type { useRetryAcquisition } from '@features/library/view/useRetryAcquisition';
import type { Selection } from '@features/library/view/useSelection';
import {
  type ListPaging,
  type ListRefresh,
  TRACK_SORT_OPTIONS,
  type SortKey,
} from '@features/library/core/library/view';
import { type ActiveView } from '@features/library/view/library/ListParts';
import { TracksList } from '@features/library/view/TracksList';
import { forTrack, useTrackRows } from '@features/library/view/track/useRows';

interface TracksViewDeps {
  query: string;
  sort: SortKey;
  isActive: boolean;
  selection: Selection;
  queue: LibraryQueueControls;
  playback: PlaybackState;
  retryMutation: ReturnType<typeof useRetryAcquisition>;
  onTrackPress: (track: TrackResponse) => void;
  onTrackMore: (track: TrackResponse, anchor: MenuAnchor) => void;
  showFailure: ShowFailure;
}

interface TracksView {
  view: ActiveView;
  tracks: readonly TrackResponse[];
  shuffleWholeLibrary: () => Promise<void>;
}

interface InFlightFlag {
  current: boolean;
}

async function runOnce(
  inFlight: InFlightFlag,
  setRunning: (running: boolean) => void,
  action: () => Promise<void>,
): Promise<void> {
  if (inFlight.current) return;
  setRunning(true);
  await action().finally(() => setRunning(false));
}

function useExclusive() {
  const inFlight = useRef(false);
  const [busy, setBusy] = useState(false);
  function setRunning(running: boolean): void {
    inFlight.current = running;
    setBusy(running);
  }
  return { busy, run: (action: () => Promise<void>) => runOnce(inFlight, setRunning, action) };
}

export function useTracksView({
  query,
  sort,
  isActive,
  selection,
  queue,
  playback,
  retryMutation,
  onTrackPress,
  onTrackMore,
  showFailure,
}: TracksViewDeps): TracksView {
  const tracksState = useLibraryTracks(query, sort, isActive);
  const { rows, find } = useTrackRows(tracksState.tracks);

  const { busy: wholeLibraryBusy, run: exclusively } = useExclusive();
  const playingId = playingLibraryTrackId(playback);

  function loadAllOrWarn() {
    return tracksState.loadAll((failure, loaded) =>
      showFailure(
        libraryFailureAlert(
          'library.load_all',
          'Playing loaded tracks only',
          `Could not load your whole library. Playing the ${loaded} tracks loaded so far.`,
          failure,
        ),
      ),
    );
  }

  function playWholeLibraryFrom(trackId: TrackId): Promise<void> {
    return exclusively(async () => {
      const whole = await loadAllOrWarn();
      const all = whole.some((t) => t.id === trackId) ? whole : tracksState.tracks;
      const { playable, startIndex } = buildPlayableQueue(all, trackId);
      queue.playFromList(playable, startIndex, { kind: 'library' });
    });
  }

  function shuffleWholeLibrary(): Promise<void> {
    return exclusively(async () => {
      const all = await loadAllOrWarn();
      const { playable } = buildPlayableQueue(all, null);
      queue.shuffleFromList(playable, { kind: 'library' });
    });
  }

  const refresh: ListRefresh = {
    refreshing: tracksState.isRefetching,
    onRefresh: tracksState.refetch,
  };

  const paging: ListPaging = {
    onEndReached: tracksState.onEndReached,
    isFetchingNextPage: tracksState.isFetchingNextPage,
    nextPageFailed: tracksState.nextPageFailed,
    onRetryNextPage: tracksState.onRetryNextPage,
  };

  return {
    tracks: tracksState.tracks,
    shuffleWholeLibrary,
    view: {
      count: tracksState.tracks.length === 0 ? 0 : tracksState.total,
      noun: 'track',
      options: TRACK_SORT_OPTIONS,
      isLoading: tracksState.isLoading,
      error: tracksState.tracks.length === 0 ? tracksState.error : null,
      onRetry: tracksState.refetch,
      content: createElement(TracksList, {
        tracks: rows,
        emptyLabel: 'No tracks yet',
        refresh,
        paging,
        shuffleBusy: wholeLibraryBusy,
        onShuffleAll: () => void shuffleWholeLibrary(),
        onPlay: (trackId) => void playWholeLibraryFrom(trackId),
        onPress: forTrack(find, onTrackPress),
        onMore: forTrack(find, onTrackMore),
        onRetry: (trackId) => retryMutation.mutate(trackId),
        isRetrying: retryMutation.isInFlight,
        isPlaying: (id) => id === playingId,
        selection,
      }),
    },
  };
}
