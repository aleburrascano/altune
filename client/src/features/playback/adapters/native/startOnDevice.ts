import type { Device } from '@shared/device';
import { registerPlaybackService } from '@features/playback/adapters/native/registerPlaybackService';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { createStartPlaybackService } from '@features/playback/adapters/native/startPlaybackService';
import { playsThroughTrackPlayer } from '@features/playback/core/playsThroughTrackPlayer';
import type { QueueStoreAccess } from '@features/playback/core/queueTypes';
import type { AudioReplacements } from '@features/playback/ports/ports';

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
