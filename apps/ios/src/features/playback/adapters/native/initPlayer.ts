import type TrackPlayer from 'react-native-track-player';
import { Capability } from 'react-native-track-player';

import { warnPlayback } from '@features/playback/core/errors';
import { withDeadline } from '@shared/timing';

const PLAYER_SETUP_TIMEOUT_MS = 15_000;
const MS_PER_SECOND = 1000;

class PlayerSetupTimeoutError extends Error {
  constructor(timeoutMs: number) {
    super(`Playback setup timed out after ${timeoutMs / MS_PER_SECOND}s`);
    this.name = 'PlayerSetupTimeoutError';
  }
}

function ignore(): void {
  return undefined;
}

type SetupPlayer = Pick<typeof TrackPlayer, 'setupPlayer' | 'updateOptions'>;

export function createEnsurePlayerSetup(
  player: SetupPlayer,
  onNotReady: () => void = ignore,
): () => Promise<void> {
  let setupPromise: Promise<void> | null = null;
  let isReady = false;
  return () => {
    if (!isReady) onNotReady();
    setupPromise ??= setupWithinBudget(player).then(
      () => {
        isReady = true;
      },
      (error: unknown) => {
        setupPromise = null;
        throw error;
      },
    );
    return setupPromise;
  };
}

function setupWithinBudget(player: SetupPlayer): Promise<void> {
  return withDeadline(setup(player), PLAYER_SETUP_TIMEOUT_MS, {
    onExpire: () => new PlayerSetupTimeoutError(PLAYER_SETUP_TIMEOUT_MS),
    onLate: (err) => warnPlayback('player setup failed after its deadline', {}, err),
  });
}

async function setup(player: SetupPlayer): Promise<void> {
  await player.setupPlayer({ autoHandleInterruptions: true });
  await player.updateOptions({
    capabilities: [
      Capability.Play,
      Capability.Pause,
      Capability.SeekTo,
      Capability.SkipToNext,
      Capability.SkipToPrevious,
    ],
    compactCapabilities: [Capability.Play, Capability.Pause, Capability.SkipToNext],
  });
}
