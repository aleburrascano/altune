import {
  Event,
  State,
  useProgress,
  usePlaybackState,
  useTrackPlayerEvents,
} from 'react-native-track-player';

import type { PlaybackPhase, PlaybackTransition } from '@shared/trackPlayer/core/types';

function phaseFromTrackPlayerState(tpState: State | undefined): PlaybackPhase {
  if (tpState === State.Buffering || tpState === State.Loading) return 'loading';
  if (tpState === State.Ended) return 'ended';
  return tpState === State.Playing ? 'playing' : 'paused';
}

export function usePhase(): PlaybackPhase {
  return phaseFromTrackPlayerState(usePlaybackState().state);
}

export function useTransitions(onTransition: (transition: PlaybackTransition) => void): void {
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

export { useProgress };
