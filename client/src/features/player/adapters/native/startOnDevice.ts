import type { Device } from '@shared/device';
import { registerPlaybackService } from '@features/player/adapters/native/registerPlaybackService';
import type { NativeSession } from '@features/player/adapters/native/nativeSession';
import { createStartPlaybackService } from '@features/player/adapters/native/startPlaybackService';
import { playsThroughTrackPlayer } from '@features/player/core/playsThroughTrackPlayer';
import type { QueueStoreAccess } from '@features/player/core/queueTypes';
import type { AudioReplacements } from '@features/player/ports/ports';

export function startPlaybackService(
  session: NativeSession,
  audioReplaced: AudioReplacements,
  queue: QueueStoreAccess,
  device: Pick<Device, 'isExpoGoRuntime'>,
): void {
  createStartPlaybackService({
    playsThroughTrackPlayer: playsThroughTrackPlayer(device),
    registerPlaybackService: () => registerPlaybackService(session, audioReplaced, queue),
  })();
}
