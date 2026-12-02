import { act, renderHook } from '@testing-library/react-native';
import fc from 'fast-check';
import {
  type PlaylistDetailResponse,
  type TrackResponse,
  asPlaylistId,
  asTrackId,
  canPlay,
  type PlaybackTrack,
} from '@shared/catalog';
import { makeIdlePlayback, trackResponseFactory } from '@testing/factories';
import { useQueuePlayback, testQueue } from '@testing/fakes/queue/testQueue';
import { TestQueueProvider } from '@testing/fakes/queue/TestQueueProvider';

import { usePlaylistPlayback } from '@features/library/view/usePlaylistPlayback';

const INITIAL_STATE = testQueue.getState();
const PLAYLIST_ID = asPlaylistId('pl1');
const STATUSES: TrackResponse['acquisition_status'][] = ['ready', 'pending', 'failed'];
const MAX_TRACKS = 30;

beforeEach(() => {
  testQueue.setState(INITIAL_STATE, true);
});

function playlistOf(statuses: readonly TrackResponse['acquisition_status'][]) {
  const tracks = statuses.map((status, i) =>
    trackResponseFactory.build({ id: asTrackId(`t${i}`), acquisition_status: status }),
  );
  const playlist: PlaylistDetailResponse = {
    id: PLAYLIST_ID,
    name: 'Road Trip',
    track_count: tracks.length,
    preview_artwork_urls: [],
    created_at: '2024-01-01T00:00:00Z',
    updated_at: '2024-01-01T00:00:00Z',
    total_duration_seconds: 0,
    tracks,
  };
  return playlist;
}

function playableIds(playlist: PlaylistDetailResponse): string[] {
  return playlist.tracks.filter((t) => canPlay(t.acquisition_status)).map((t) => t.id);
}

function idOf(track: PlaybackTrack | null): string | null {
  return track?.source.kind === 'library' ? track.source.trackId : null;
}

function shufflePlaylist(playlist: PlaylistDetailResponse): void {
  const { result } = renderHook(
    () => usePlaylistPlayback(PLAYLIST_ID, playlist, useQueuePlayback(makeIdlePlayback())),
    {
      wrapper: ({ children }) => <TestQueueProvider>{children}</TestQueueProvider>,
    },
  );
  act(() => {
    result.current.shuffle();
  });
}

function idsHeardInOnePass(): (string | null)[] {
  const queue = testQueue.getState();
  const heard = [idOf(queue.currentTrack())];
  for (let step = 1; step < queue.playOrder.length; step++) heard.push(idOf(queue.skipToNext()));
  return heard;
}

describe('playlist Shuffle, through the real queue', () => {
  it('starts at the first position and plays every playable track exactly once', () => {
    fc.assert(
      fc.property(
        fc.array(fc.constantFrom(...STATUSES), { minLength: 1, maxLength: MAX_TRACKS }),
        (statuses) => {
          testQueue.setState(INITIAL_STATE, true);
          const playlist = playlistOf(statuses);
          const expected = playableIds(playlist);
          fc.pre(expected.length > 0);

          shufflePlaylist(playlist);

          expect(testQueue.getState().currentIndex).toBe(0);
          expect(idsHeardInOnePass().sort()).toEqual([...expected].sort());
        },
      ),
    );
  });
});
