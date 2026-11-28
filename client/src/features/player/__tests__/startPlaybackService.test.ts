import { createStartPlaybackService } from '@features/player/adapters/native/startPlaybackService';
import { installPlaybackPort, playbackPort } from '@features/player/core/playerRuntime';
import type { PlaybackPort } from '@features/player/ports/ports';
import { createMemoryPlaybackPort, testStores } from '@features/player/__tests__/fakes';

const STARTS = 2;

function memoryPort(): PlaybackPort {
  return createMemoryPlaybackPort({});
}

function start(playsThroughTrackPlayer: boolean) {
  const register = jest.fn();
  const port = memoryPort();
  createStartPlaybackService({
    port,
    stores: testStores(),
    playsThroughTrackPlayer,
    registerPlaybackService: register,
  })();
  return { register, port };
}

let restorePort: () => void;

beforeEach(() => {
  restorePort = installPlaybackPort(memoryPort());
});

afterEach(() => {
  restorePort();
});

describe('startPlaybackService', () => {
  it('registers the service once when playback goes through the track player', () => {
    expect(start(true).register).toHaveBeenCalledTimes(1);
  });

  it('never registers the service when playback does not go through the track player', () => {
    expect(start(false).register).not.toHaveBeenCalled();
  });

  it.each([true, false])('installs its port for callers when the flag is %s', (flag) => {
    const { port } = start(flag);

    expect(playbackPort()).toBe(port);
  });

  it('registers once per start, so a later start registers again', () => {
    const register = jest.fn();
    const startIt = createStartPlaybackService({
      port: memoryPort(),
      stores: testStores(),
      playsThroughTrackPlayer: true,
      registerPlaybackService: register,
    });

    startIt();
    startIt();

    expect(register).toHaveBeenCalledTimes(STARTS);
  });
});
