import React from 'react';
import { act, renderHook } from '@testing-library/react-native';

import { signInTestUser } from '@testing/signInTestUser';
import { testAppAuth, testLifecycle, testTelemetry, TestServices } from '@testing/test/services';
import { partialOf } from '@testing/typedDoubles';
import { asTrackId } from '@shared/catalog';
import {
  usePlayback,
  PlayerProvider,
  createNativeSession,
  createPlayerStores,
  createTrackPlayerPlayback,
} from '@features/playback';
import { createTestPlaybackHttp } from '@testing/test/api';
import { testPlayerQueue, testQueue } from '@testing/fakes/playback/testQueue';
import { WebPlaybackProvider } from '@features/playback/view/WebPlaybackProvider';

const stores = createPlayerStores(testTelemetry);
const port = createTestPlaybackHttp({ pinnedUri: () => undefined });
const session = createNativeSession({
  port,
  stores,
  lifecycle: testLifecycle,
  authSource: testAppAuth.source,
  artworkPlaceholderUri: () => '',
});
const navigation = {
  openPlayer: () => undefined,
  openLyrics: () => undefined,
  openQueue: () => undefined,
  close: () => undefined,
};

const { __http } = require('@testing/doubles/fetch.js');

const PRESIGNED_URL = 'https://bucket.example/track-1.mp3?X-Amz-Signature=abc';

function fakeAudioElement(): HTMLAudioElement {
  const audio = {
    src: '',
    paused: true,
    ended: false,
    readyState: 0,
    currentTime: 0,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
    removeAttribute: () => {
      audio.src = '';
    },
    load: () => undefined,
    pause: () => undefined,
    play: () => Promise.resolve(),
  };
  return partialOf<HTMLAudioElement>(audio);
}

describe('mh08: the web provider presigns every library source', () => {
  it('plays a library track without ever requesting GET /v1/tracks/{id}/audio', async () => {
    await signInTestUser();
    __http.reply('POST /v1/audio-urls', {
      status: 200,
      json: { urls: [{ track_id: 'track-1', url: PRESIGNED_URL, version: '1' }] },
    });
    const audio = fakeAudioElement();
    const wrapper = ({ children }: { children: React.ReactNode }) =>
      React.createElement(
        TestServices,
        null,
        React.createElement(
          PlayerProvider,
          {
            port,
            native: createTrackPlayerPlayback(session, testQueue),
            navigation,
            stores,
            queue: testPlayerQueue,
          },
          React.createElement(WebPlaybackProvider, { createAudio: () => audio }, children),
        ),
      );
    const { result } = renderHook(() => usePlayback(), { wrapper });

    await act(() =>
      result.current.play({
        source: { kind: 'library', trackId: asTrackId('track-1') },
        title: 'A Title',
        artist: 'An Artist',
        artworkUrl: null,
      }),
    );

    const requested = __http.requests.map(
      (request: { method: string; path: string }) => `${request.method} ${request.path}`,
    );
    expect(requested).toEqual(['POST /v1/audio-urls']);
    expect(audio.src).toBe(PRESIGNED_URL);
  });
});
