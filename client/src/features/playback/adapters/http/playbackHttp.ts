import type { AudioApi, LyricsApi, PlaybackApi, TracksApi } from '@shared/apiClient';

import {
  parseQueueState,
  queueRejection,
  toLibraryTrack,
  toSavedQueue,
  toWireQueue,
} from '@features/playback/adapters/http/mapping';
import type { PinnedAudio, PlaybackPort } from '@features/playback/ports/ports';

interface PlaybackHttpDeps {
  audio: AudioApi;
  lyrics: LyricsApi;
  playback: PlaybackApi;
  tracks: Pick<TracksApi, 'getAllTracks'>;
}

export function createPlaybackHttp(
  pinned: PinnedAudio,
  { audio, lyrics, playback, tracks }: PlaybackHttpDeps,
): PlaybackPort {
  const { audioRequestHeaders, audioStreamUrl, fetchAudioUrls, recoverAudio } = audio;
  const { getLyrics } = lyrics;
  const { getQueueState, saveQueueState } = playback;
  const { getAllTracks } = tracks;
  return {
    pinnedUri: (trackId, expectedVersion) => pinned.pinnedUri(trackId, expectedVersion),
    audioStreamUrl: (trackId) => audioStreamUrl(trackId),
    audioRequestHeaders: () => audioRequestHeaders(),
    recoverAudio: (trackId) => recoverAudio(trackId),
    fetchAudioUrls: (trackIds) => fetchAudioUrls(trackIds),
    getQueueState: async () => {
      const parsed = parseQueueState(await getQueueState());
      return parsed.ok ? { ok: true, value: toSavedQueue(parsed.value) } : parsed;
    },
    saveQueueState: async (queue) => {
      try {
        await saveQueueState(toWireQueue(queue));
      } catch (err: unknown) {
        throw queueRejection(err) ?? err;
      }
    },
    getLyrics: (query, signal) => getLyrics(query, signal),
    getAllTracks: async () => {
      const { items, truncated } = await getAllTracks({});
      return { items: items.map(toLibraryTrack), truncated };
    },
  };
}
