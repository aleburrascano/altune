import { useQueueStore } from '@features/playback/view/usePlayerQueue';
import { useEffect, useState, type ReactNode } from 'react';

import { useSessionLifecycle } from '@shared/session';
import type { PlaybackContextValue } from '@features/playback/ports/ports';
import { type PlaybackState, trackKey, type PlaybackTrack } from '@shared/catalog';
import { PlaybackContext } from '@features/playback/view/usePlayback';
import { derivePlaybackState } from '@features/playback/core/derivePlaybackState';
import { usePhase } from '@shared/trackPlayer';
import { useNativePlayback, usePlayerQueue } from '@features/playback/view/PlayerProvider';
import { usePlaybackErrorFor } from '@features/playback/view/usePlaybackErrorFor';
import { usePlaybackPosition } from '@features/playback/view/usePlaybackPosition';
import { usePlaybackSignals } from '@features/playback/view/usePlaybackSignals';
import { useQueueResume } from '@features/playback/view/useQueueResume';

interface DisplayedTrack {
  track: PlaybackTrack | null;
  syncedQueueTrack: PlaybackTrack | null;
}

function withTrack(next: PlaybackTrack | null) {
  return (prev: DisplayedTrack): DisplayedTrack => ({ ...prev, track: next });
}

interface TrackPlayerPlaybackProviderProps {
  children: ReactNode;
}

export function TrackPlayerPlaybackProvider({ children }: TrackPlayerPlaybackProviderProps) {
  const playback = useNativePlayback();
  const queue = usePlayerQueue().store;
  const { onSignOut } = useSessionLifecycle();
  const [displayed, setDisplayed] = useState<DisplayedTrack>(() => ({
    track: null,
    syncedQueueTrack: queue.getState().currentTrack(),
  }));
  const { track, syncedQueueTrack } = displayed;
  function setTrack(next: PlaybackTrack | null) {
    setDisplayed(withTrack(next));
  }
  const failure = usePlaybackErrorFor(track ? trackKey(track) : null);

  const phase = usePhase();

  useEffect(() => {
    void playback.ensureSetup();
  }, [playback]);

  const { positionMs, livePositionMs, durationMs } = usePlaybackPosition(track);

  const isPlaying = phase === 'playing';

  const [native] = useState(() => playback.createActions(setTrack, isPlaying));
  useEffect(() => {
    native.syncIsPlaying(isPlaying);
  });

  const state: PlaybackState = derivePlaybackState({
    track,
    failure,
    phase,
    positionMs,
    durationMs,
  });

  usePlaybackSignals({
    track,
    positionMs: livePositionMs,
    durationMs,
  });

  const repeatMode = useQueueStore((s) => s.repeatMode);
  useEffect(() => {
    void playback.applyRepeatMode(repeatMode);
  }, [playback, repeatMode]);

  const currentQueueTrack = useQueueStore((s) => s.currentTrack());

  if (currentQueueTrack && currentQueueTrack !== syncedQueueTrack) {
    native.rememberTrack(currentQueueTrack);
    setDisplayed({ track: currentQueueTrack, syncedQueueTrack: currentQueueTrack });
  }

  useEffect(() => onSignOut(() => setDisplayed(withTrack(null))), [onSignOut]);

  useQueueResume();

  const value: PlaybackContextValue = { ...state, ...native.controls };

  return <PlaybackContext.Provider value={value}>{children}</PlaybackContext.Provider>;
}
