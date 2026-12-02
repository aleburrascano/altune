import { testQueue } from '@testing/fakes/queue/testQueue';
import { playbackHttp } from '@features/player/adapters/http/playbackHttp';
import { startPlaybackService } from '@features/player/adapters/native/startOnDevice';
import { installPlaybackPort, playbackPort } from '@features/player/core/playerRuntime';
import {
  audioReplacements,
  createMemoryPlaybackPort,
  testStores,
} from '@features/player/__tests__/fakes';
import type * as PlayerDoor from '@features/player/core/playerRuntime';

const pinnedAudio = { pinnedUri: () => 'file:///pinned.mp3' };

describe('activePlaybackPort', () => {
  it('has no port until the composition root installs one', () => {
    jest.isolateModules(() => {
      const fresh: typeof PlayerDoor = require('@features/player/core/playerRuntime');

      expect(() => fresh.playbackPort()).toThrow('no playback port installed');
    });
  });

  it('is the http adapter once the playback service starts', () => {
    startPlaybackService(testStores(), pinnedAudio, audioReplacements, testQueue);

    expect(playbackPort()).toEqual({ ...playbackHttp, ...pinnedAudio });
  });

  it('is the installed port until it is restored', () => {
    startPlaybackService(testStores(), pinnedAudio, audioReplacements, testQueue);
    const fake = createMemoryPlaybackPort();

    const restore = installPlaybackPort(fake);
    expect(playbackPort()).toBe(fake);

    restore();
    expect(playbackPort()).toEqual({ ...playbackHttp, ...pinnedAudio });
  });
});
