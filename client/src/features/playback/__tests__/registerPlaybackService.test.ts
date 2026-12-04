import { trackKey } from '@shared/catalog';
import { testQueue } from '@testing/fakes/playback/testQueue';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { signInTestUser } from '@testing/signInTestUser';
import { trackPlayerDoubleOf } from '@testing/fakes/trackPlayerDoubleOf';
import { registerPlaybackService as registerPlaybackServiceOn } from '@features/playback/adapters/native/registerPlaybackService';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import type { AudioReplacements } from '@features/playback/ports/ports';
import type { QueueStoreAccess } from '@features/playback/core/queueTypes';
import {
  audioReplacements,
  createMemoryPlaybackPort,
  createTestSession,
} from '@features/playback/__tests__/fakes';
import { libraryTrackWithId } from '@features/playback/__tests__/fixtures';

const __player = trackPlayerDoubleOf(jest.requireMock('react-native-track-player'));

const NATIVE_QUEUE_OP_TIMEOUT_MS = 15_000;
const DEADLINES_TO_SETTLE = 3;

const A = libraryTrackWithId('a');
const B = libraryTrackWithId('b');
const C = libraryTrackWithId('c');

let session: NativeSession;
let stopService: (() => void) | null = null;

function registerPlaybackService(
  replacements: AudioReplacements,
  queue: QueueStoreAccess,
): () => void {
  return registerPlaybackServiceOn(session, replacements, queue);
}

function holdNativeQueueOpsPastTheirDeadline(): void {
  session.queueLock.run(() => new Promise<void>(() => undefined)).catch(() => undefined);
}

async function passDeadlines(): Promise<void> {
  for (let i = 0; i < DEADLINES_TO_SETTLE; i += 1) {
    await jest.advanceTimersByTimeAsync(NATIVE_QUEUE_OP_TIMEOUT_MS);
  }
}

function nativeHoldsQueue(): void {
  const held = [A, B, C].map((t) => ({ id: trackKey(t) }));
  __player.answer('getQueue', held);
  __player.answer('getActiveTrack', held[0]);
  __player.answer('getActiveTrackIndex', 0);
}

beforeEach(async () => {
  __player.reset();
  await signInTestUser();
  session = createTestSession({
    ...createMemoryPlaybackPort(),
    pinnedUri: testOffline.resolvePinnedUri,
  });
  testQueue.getState().loadQueue([A, B, C], 0, null);
  nativeHoldsQueue();
  jest.useFakeTimers();
});

afterEach(() => {
  jest.useRealTimers();
  stopService?.();
  stopService = null;
});

describe('registerPlaybackService repairs the native queue after a queue timeout', () => {
  it('rebuilds the upcoming tracks from the queue store once a native queue operation times out', async () => {
    stopService = registerPlaybackService(audioReplacements, testQueue);

    holdNativeQueueOpsPastTheirDeadline();
    await passDeadlines();

    expect(__player.calls('removeUpcomingTracks').length).toBeGreaterThan(0);
  });

  it('stops repairing once the registration is undone', async () => {
    const stop = registerPlaybackService(audioReplacements, testQueue);
    stop();

    holdNativeQueueOpsPastTheirDeadline();
    await passDeadlines();

    expect(__player.calls('removeUpcomingTracks')).toHaveLength(0);
  });
});
