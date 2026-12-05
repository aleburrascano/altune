import { renderHook } from '@testing-library/react-native';
import {
  type PlaylistDetailResponse,
  type TrackResponse,
  asPlaylistId,
  asTrackId,
} from '@shared/catalog';
import { playlistDetailResponseFactory, trackResponseFactory } from '@testing/factories';

import type { LibraryQueueControls } from '@features/library/core/queueTypes';
import { usePlaylistPlayback } from '@features/library/view/usePlaylistPlayback';

const PLAYLIST_ID = asPlaylistId('pl1');

function track(id: string, status: TrackResponse['acquisition_status'] = 'ready'): TrackResponse {
  return trackResponseFactory.build({
    id: asTrackId(id),
    title: `Track ${id}`,
    artist: 'An Artist',
    album: null,
    duration_seconds: 180,
    added_at: '2024-01-01T00:00:00Z',
    acquisition_status: status,
    artwork_url: null,
    failure_reason: null,
    year: null,
    genre: null,
    track_number: null,
    album_artist: null,
    isrc: null,
    audio_ref: null,
  });
}

function playlist(tracks: TrackResponse[]): PlaylistDetailResponse {
  return playlistDetailResponseFactory.build({
    id: PLAYLIST_ID,
    name: 'Road Trip',
    created_at: '2024-01-01T00:00:00Z',
    updated_at: '2024-01-01T00:00:00Z',
    tracks,
  });
}

beforeEach(() => {
  jest.clearAllMocks();
});

describe('usePlaylistPlayback', () => {
  const source = { kind: 'playlist', playlistId: PLAYLIST_ID, name: 'Road Trip' };

  function setup(data: PlaylistDetailResponse | undefined) {
    const queue = {
      playFromList: jest.fn<void, Parameters<LibraryQueueControls['playFromList']>>(),
      shuffleFromList: jest.fn<void, Parameters<LibraryQueueControls['shuffleFromList']>>(),
    };
    const { result } = renderHook(() => usePlaylistPlayback(PLAYLIST_ID, data, queue));
    return { queue, controls: result.current };
  }

  it('is a no-op without a playlist or without playable tracks', () => {
    for (const data of [undefined, playlist([track('a', 'failed')])]) {
      const { queue, controls } = setup(data);
      controls.play();
      controls.shuffle();
      expect(queue.playFromList).not.toHaveBeenCalled();
      expect(queue.shuffleFromList).not.toHaveBeenCalled();
    }
  });

  it('plays from the first track and from a chosen track with the playlist source', () => {
    const { queue, controls } = setup(playlist([track('a'), track('b'), track('c')]));
    controls.play();
    expect(queue.playFromList).toHaveBeenLastCalledWith(expect.any(Array), 0, source);
    controls.playFrom(asTrackId('c'));
    const CHOSEN_TRACK_INDEX = 2;
    expect(queue.playFromList).toHaveBeenLastCalledWith(
      expect.any(Array),
      CHOSEN_TRACK_INDEX,
      source,
    );
    const TRACKS_IN_THE_PLAYLIST = 3;
    expect(queue.playFromList.mock.calls[1]?.[0]).toHaveLength(TRACKS_IN_THE_PLAYLIST);
  });

  it('shuffle hands every playable track to one shuffled load', () => {
    const playableIds = ['a', 'c'];
    const { queue, controls } = setup(playlist([track('a'), track('b', 'failed'), track('c')]));
    controls.shuffle();
    const [shuffled, passedSource] = queue.shuffleFromList.mock.calls[0]!;
    const ids = shuffled.map((t) => (t.source.kind === 'library' ? t.source.trackId : null));
    expect(ids).toEqual(playableIds);
    expect(passedSource).toEqual(source);
    expect(queue.playFromList).not.toHaveBeenCalled();
  });
});
