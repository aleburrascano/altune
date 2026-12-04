import TrackPlayer from 'react-native-track-player';

import type { QueueStoreAccess } from '@features/playback/core/queueTypes';
import type { AudioReplacements } from '@features/playback/ports/ports';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { altuneWidgetBridge } from '@features/playback/adapters/native/altuneWidgetBridge';
import { reconcileAfterQueueTimeouts } from '@features/playback/adapters/native/loadNativeTrack';
import {
  createPlaybackService,
  resetPlaybackForSignOut,
} from '@features/playback/adapters/native/playbackService';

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
  const stopResetting = session.lifecycle.onSignOut(() => resetPlaybackForSignOut(session, queue));
  return () => {
    stopReconciling();
    stopResetting();
  };
}
