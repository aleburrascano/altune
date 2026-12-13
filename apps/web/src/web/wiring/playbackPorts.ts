import type {
  PlaybackPort as LibraryPlayback,
  NowPlaying,
  NowPlayingStore,
  PlayOutcome,
  PlayRequest,
} from '@features/library';
import type { Player } from '@features/playback';
import { libraryQueueTrack, previewQueueTrack } from '@features/playback';
import type { PlaybackPort as SearchPlayback } from '@features/search';
import { strings } from '@generated/strings';

const NOTHING_TO_PLAY = strings.app.nothingToPlay.status;

function playLibrary(player: Player, request: PlayRequest, startIndex: number): PlayOutcome {
  if (request.tracks.length === 0) return { started: false, notice: NOTHING_TO_PLAY };
  player.playTracks(request.tracks.map(libraryQueueTrack), startIndex);
  return { started: true, notice: null };
}

function createNowPlaying(player: Player): NowPlayingStore {
  let last: NowPlaying = { trackId: null, paused: true };
  return {
    subscribe: player.subscribe,
    getSnapshot: () => {
      const { current, phase } = player.getSnapshot();
      const trackId = current?.trackId ?? null;
      const paused = phase !== 'playing' && phase !== 'loading';
      if (last.trackId !== trackId || last.paused !== paused) last = { trackId, paused };
      return last;
    },
  };
}

export function createLibraryPlayback(
  player: Player,
  random: () => number = Math.random,
): LibraryPlayback {
  return {
    nowPlaying: createNowPlaying(player),
    play: (request) => playLibrary(player, request, 0),
    shuffle: (request) => {
      const start = Math.floor(random() * request.tracks.length);
      const outcome = playLibrary(player, request, start);
      if (outcome.started) player.toggleShuffle();
      return outcome;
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
        player.playTracks([previewQueueTrack(request.url, request.title, request)], 0);
        return { started: true, notice: null };
      }
      if (request.tracks.length === 0) return { started: false, notice: NOTHING_TO_PLAY };
      player.playTracks(request.tracks.map(libraryQueueTrack), 0);
      return { started: true, notice: null };
    },
  };
}
