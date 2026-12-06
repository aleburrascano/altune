import { libraryQueueTrack, previewQueueTrack } from '@features/playback';
import type { Player } from '@features/playback';
import type { PlaybackPort as LibraryPlayback } from '@features/library';
import type { PlaybackPort as SearchPlayback } from '@features/search';

const NOTHING_TO_PLAY = 'There is nothing to play yet.';

export function createLibraryPlayback(player: Player): LibraryPlayback {
  return {
    play: (request) => {
      if (request.tracks.length === 0) return { started: false, notice: NOTHING_TO_PLAY };
      player.playTracks(request.tracks.map(libraryQueueTrack), 0);
      return { started: true, notice: null };
    },
    queue: ({ where, track }) => {
      const queued = [libraryQueueTrack(track)];
      if (where === 'next') player.playNext(queued);
      else player.enqueue(queued);
      return { started: true, notice: null };
    },
    warm: (trackIds) => {
      player.warm(trackIds);
    },
  };
}

export function createSearchPlayback(player: Player): SearchPlayback {
  return {
    play: (request) => {
      if (request.kind === 'preview') {
        player.playTracks([previewQueueTrack(request.url, request.title)], 0);
        return { started: true, notice: null };
      }
      if (request.tracks.length === 0) return { started: false, notice: NOTHING_TO_PLAY };
      player.playTracks(request.tracks.map(libraryQueueTrack), 0);
      return { started: true, notice: null };
    },
  };
}
