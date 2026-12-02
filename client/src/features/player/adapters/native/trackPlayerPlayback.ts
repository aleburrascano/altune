import type {
  QueueStoreAccess,
  RepeatMode as QueueRepeatMode,
} from '@features/player/core/queueTypes';
import TrackPlayer, {
  Event,
  RepeatMode,
  State,
  useProgress,
  usePlaybackState,
  useTrackPlayerEvents,
} from 'react-native-track-player';

import type { PlayerPhase } from '@features/player/core/derivePlaybackState';
import {
  createNativePlaybackActions,
  ignoringNativeRejection,
} from '@features/player/adapters/native/createNativePlaybackActions';
import type { NativeSession } from '@features/player/adapters/native/nativeSession';
import { createQueueSaver } from '@features/player/adapters/native/queueSaver';
import { restoreSavedQueue } from '@features/player/adapters/native/restoreSavedQueue';
import type { NativePlayback, PlaybackTransition } from '@features/player/ports/ports';

const NATIVE_REPEAT: Record<QueueRepeatMode, RepeatMode> = {
  off: RepeatMode.Off,
  all: RepeatMode.Queue,
  one: RepeatMode.Track,
};

function phaseFromTrackPlayerState(tpState: State | undefined): PlayerPhase {
  if (tpState === State.Buffering || tpState === State.Loading) return 'loading';
  if (tpState === State.Ended) return 'ended';
  return tpState === State.Playing ? 'playing' : 'paused';
}

function usePhase(): PlayerPhase {
  return phaseFromTrackPlayerState(usePlaybackState().state);
}

function useTransitions(onTransition: (transition: PlaybackTransition) => void): void {
  useTrackPlayerEvents([Event.PlaybackActiveTrackChanged, Event.PlaybackQueueEnded], (event) => {
    if (event.type === Event.PlaybackActiveTrackChanged) {
      onTransition({
        kind: 'trackChanged',
        lastIndex: event.lastIndex,
        lastPositionSeconds: event.lastPosition,
        lastTrackDurationSeconds: event.lastTrack?.duration,
      });
      return;
    }
    onTransition({ kind: 'queueEnded', index: event.track, positionSeconds: event.position });
  });
}

export function createTrackPlayerPlayback(
  session: NativeSession,
  queue: QueueStoreAccess,
): NativePlayback {
  const { ensureSetup } = session;
  return {
    useProgress,
    usePhase,
    useTransitions,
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
