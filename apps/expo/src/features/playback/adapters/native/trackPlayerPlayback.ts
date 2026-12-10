import type {
  QueueStoreAccess,
  RepeatMode as QueueRepeatMode,
} from '@features/playback/core/queueTypes';
import TrackPlayer, { RepeatMode } from 'react-native-track-player';

import {
  createNativePlaybackActions,
  ignoringNativeRejection,
} from '@features/playback/adapters/native/createNativePlaybackActions';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { createQueueSaver } from '@features/playback/adapters/native/queue/saver';
import { restoreSavedQueue } from '@features/playback/adapters/native/restoreSavedQueue';
import type { NativePlayback } from '@features/playback/ports/ports';

const NATIVE_REPEAT: Record<QueueRepeatMode, RepeatMode> = {
  off: RepeatMode.Off,
  all: RepeatMode.Queue,
  one: RepeatMode.Track,
};

export function createTrackPlayerPlayback(
  session: NativeSession,
  queue: QueueStoreAccess,
): NativePlayback {
  const { ensureSetup } = session;
  return {
    ensureSetup: () => ignoringNativeRejection(ensureSetup),
    applyRepeatMode: (mode) =>
      ignoringNativeRejection(async () => {
        await ensureSetup();
        await TrackPlayer.setRepeatMode(NATIVE_REPEAT[mode]);
      }),
    createActions: (setTrack, initialIsPlaying) =>
      createNativePlaybackActions(session, queue, setTrack, initialIsPlaying),
    restoreSavedQueue: (markPlaceholder) => restoreSavedQueue(session, queue, markPlaceholder),
    createQueueSaver: (isSkippable) => createQueueSaver(session, queue, isSkippable),
  };
}
