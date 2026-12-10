import { useQueueStore } from '@features/playback/view/queue/usePlayerQueue';
import { useEffect, useState } from 'react';

import type { PlaybackTrack } from '@shared/catalog';

import { useIsForeground } from '@shared/lifecycle';

import { progressSecondsToMs } from '@features/playback/core/time';
import { useProgress } from '@shared/trackPlayer';
import { usePlayerQueue } from '@features/playback/view/PlayerProvider';

const PROGRESS_INTERVAL_MS = 500;

export interface PlaybackPosition {
  positionMs: number;
  livePositionMs: number;
  durationMs: number;
}

export function usePlaybackPosition(track: PlaybackTrack | null): PlaybackPosition {
  const progress = useProgress(PROGRESS_INTERVAL_MS);
  const isForeground = useIsForeground();

  const livePositionMs = progressSecondsToMs(progress.position);
  const queue = usePlayerQueue().store;
  const resumePositionMs = useQueueStore((s) => s.resumePositionMs);
  const displayPositionMs = livePositionMs > 0 ? livePositionMs : resumePositionMs;
  useEffect(() => {
    if (livePositionMs > 0 && resumePositionMs > 0) {
      queue.getState().setResumePosition(0);
    }
  }, [livePositionMs, resumePositionMs, queue]);
  const [frozenPositionMs, setFrozenPositionMs] = useState(0);
  const [wasForeground, setWasForeground] = useState(isForeground);
  if (wasForeground !== isForeground) {
    setWasForeground(isForeground);
    if (!isForeground) setFrozenPositionMs(displayPositionMs);
  }
  const positionMs = isForeground ? displayPositionMs : frozenPositionMs;
  const rawDurationMs = progressSecondsToMs(progress.duration);

  const trackDurationMs =
    track?.durationSeconds != null && Number.isFinite(track.durationSeconds)
      ? progressSecondsToMs(track.durationSeconds)
      : 0;

  const durationMs = rawDurationMs || trackDurationMs;

  return { positionMs, livePositionMs, durationMs };
}
