import type { LibraryQueueControls, LibraryQueueSource } from '@features/library/core/queueTypes';
import {
  type PlaylistId,
  type PlaylistDetailResponse,
  type TrackId,
  buildPlayableQueue,
} from '@shared/catalog';
type QueueControls = Pick<LibraryQueueControls, 'playFromList' | 'shuffleFromList'>;

interface PlaylistPlayback {
  play: () => void;
  shuffle: () => void;
  playFrom: (trackId: TrackId) => void;
}

export function usePlaylistPlayback(
  playlistId: PlaylistId,
  playlist: PlaylistDetailResponse | undefined,
  queue: QueueControls,
): PlaylistPlayback {
  function source(name: string): LibraryQueueSource {
    return { kind: 'playlist', playlistId, name };
  }

  function startAt(trackId: TrackId | null): void {
    if (!playlist) return;
    const { playable, startIndex } = buildPlayableQueue(playlist.tracks, trackId);
    if (playable.length === 0) return;
    queue.playFromList(playable, startIndex, source(playlist.name));
  }

  return {
    play: () => {
      startAt(playlist?.tracks[0]?.id ?? null);
    },
    shuffle: () => {
      if (!playlist) return;
      const { playable } = buildPlayableQueue(playlist.tracks, null);
      if (playable.length === 0) return;
      queue.shuffleFromList(playable, source(playlist.name));
    },
    playFrom: (trackId) => {
      startAt(trackId);
    },
  };
}
