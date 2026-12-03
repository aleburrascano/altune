import TrackPlayer from 'react-native-track-player';

import { onSignOut } from '@shared/session';

import type { QueueStoreAccess } from '@features/player/core/queueTypes';
import type { AudioReplacements } from '@features/player/ports/ports';
import type { NativeSession } from '@features/player/adapters/native/nativeSession';
import { altuneWidgetBridge } from '@features/player/adapters/native/altuneWidgetBridge';
import { reconcileAfterQueueTimeouts } from '@features/player/adapters/native/loadNativeTrack';
import {
  createPlaybackService,
  resetPlaybackForSignOut,
} from '@features/player/adapters/native/playbackService';

export function registerPlaybackService(
  session: NativeSession,
  audioReplaced: AudioReplacements,
  queue: QueueStoreAccess,
): () => void {
  const playbackService = createPlaybackService({
    session,
    widget: altuneWidgetBridge,
    audioReplaced,
    queue,
  });
  TrackPlayer.registerPlaybackService(() => playbackService);
  const stopReconciling = reconcileAfterQueueTimeouts(session, queue);
  const stopResetting = onSignOut(() => resetPlaybackForSignOut(session, queue));
  return () => {
    stopReconciling();
    stopResetting();
  };
}
