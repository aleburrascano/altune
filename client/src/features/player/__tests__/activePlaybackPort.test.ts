import { playbackHttp } from '@features/player/adapters/http/playbackHttp';
import { startPlaybackService } from '@features/player/adapters/native/startOnDevice';
import { installPlaybackPort, playbackPort } from '@features/player/core/playerRuntime';
import { createMemoryPlaybackPort, testStores } from '@features/player/__tests__/fakes';
import type * as PlayerDoor from '@features/player/core/playerRuntime';

describe('activePlaybackPort', () => {
  it('has no port until the composition root installs one', () => {
    jest.isolateModules(() => {
      const fresh: typeof PlayerDoor = require('@features/player/core/playerRuntime');

      expect(() => fresh.playbackPort()).toThrow('no playback port installed');
    });
  });

  it('is the http adapter once the playback service starts', () => {
    startPlaybackService(testStores());

    expect(playbackPort()).toBe(playbackHttp);
  });

  it('is the installed port until it is restored', () => {
    startPlaybackService(testStores());
    const fake = createMemoryPlaybackPort();

    const restore = installPlaybackPort(fake);
    expect(playbackPort()).toBe(fake);

    restore();
    expect(playbackPort()).toBe(playbackHttp);
  });
});
