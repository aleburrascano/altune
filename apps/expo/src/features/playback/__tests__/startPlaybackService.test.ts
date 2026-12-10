import { createStartPlaybackService } from '@features/playback/adapters/native/startPlaybackService';

const STARTS = 2;

function start(playsThroughTrackPlayer: boolean) {
  const register = jest.fn();
  createStartPlaybackService({
    playsThroughTrackPlayer,
    registerPlaybackService: register,
  })();
  return { register };
}

describe('startPlaybackService', () => {
  it('registers the service once when playback goes through the track player', () => {
    expect(start(true).register).toHaveBeenCalledTimes(1);
  });

  it('never registers the service when playback does not go through the track player', () => {
    expect(start(false).register).not.toHaveBeenCalled();
  });

  it('registers once per start, so a later start registers again', () => {
    const register = jest.fn();
    const startIt = createStartPlaybackService({
      playsThroughTrackPlayer: true,
      registerPlaybackService: register,
    });

    startIt();
    startIt();

    expect(register).toHaveBeenCalledTimes(STARTS);
  });
});
