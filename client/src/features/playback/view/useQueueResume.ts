import type { PlayerQueueStore } from '@features/playback/core/queueTypes';
import { useEffect, useRef } from 'react';

import { useAppStateChange } from '@shared/lifecycle';

import { useNativePlayback } from '@features/playback/view/PlayerProvider';

const SAVE_INTERVAL_MS = 15_000;

type NativePlaybackPort = ReturnType<typeof useNativePlayback>;

interface SaverRef {
  current: (() => Promise<void>) | null;
}
interface GenerationRef {
  current: number | null;
}

function saveQueue(
  playback: NativePlaybackPort,
  saverRef: SaverRef,
  placeholderGenerationRef: GenerationRef,
): Promise<void> {
  function isSkippable(state: PlayerQueueStore): boolean {
    return (
      state.tracks.length === 0 ||
      placeholderGenerationRef.current === state.generation ||
      state.currentTrack()?.source.kind !== 'library'
    );
  }
  saverRef.current ??= playback.createQueueSaver(isSkippable);
  return saverRef.current();
}

export function useQueueResume() {
  const playback = useNativePlayback();
  const saveTimerRef = useRef<ReturnType<typeof setInterval> | null>(null);
  const restoredRef = useRef(false);
  const placeholderGenerationRef = useRef<number | null>(null);
  const saverRef = useRef<(() => Promise<void>) | null>(null);

  useEffect(() => {
    if (restoredRef.current) return;
    restoredRef.current = true;

    void playback.restoreSavedQueue((generation) => {
      placeholderGenerationRef.current = generation;
    });
  }, [playback]);

  useEffect(() => {
    saveTimerRef.current = setInterval(() => {
      void saveQueue(playback, saverRef, placeholderGenerationRef);
    }, SAVE_INTERVAL_MS);
    return () => {
      if (saveTimerRef.current) clearInterval(saveTimerRef.current);
    };
  }, [playback]);

  useAppStateChange((state) => {
    if (state === 'background' || state === 'inactive') {
      void saveQueue(playback, saverRef, placeholderGenerationRef);
    }
  });
}
