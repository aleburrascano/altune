import { trackKey, type PlaybackTrack, type TrackKey } from '@shared/catalog';
import type { QueuePlan, QueueStep } from '@features/playback/core/queue/resume';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/playback/core/queueTypes';

export function queueGeneration(queue: QueueStoreAccess): number {
  return queue.getState().generation;
}

export function currentQueueTrack(queue: QueueStoreAccess): PlaybackTrack | null {
  return queue.getState().currentTrack();
}

export function queueTrackAt(queue: QueueStoreAccess, key: TrackKey): PlaybackTrack | null {
  return orderedQueueTracks(queue.getState()).find((t) => trackKey(t) === key) ?? null;
}

export function syncQueueIndex(queue: QueueStoreAccess, index: number, key?: string): number {
  queue.getState().syncCurrentIndex(index, key);
  return queue.getState().currentIndex;
}

function applyStep(queue: QueueStoreAccess, step: QueueStep): void {
  const state = queue.getState();
  switch (step.kind) {
    case 'load':
      state.loadQueue(step.tracks, step.startIndex, step.source);
      return;
    case 'restore':
      state.restoreQueue(step.options);
      return;
    case 'resumePosition':
      state.setResumePosition(step.positionMs);
      return;
    case 'shuffled':
      state.setShuffled(true);
      return;
    case 'repeatMode':
      state.setRepeatMode(step.mode);
      return;
    case 'clear':
      state.clearQueue();
      return;
  }
}

export function applyQueuePlan(queue: QueueStoreAccess, plan: QueuePlan): void {
  for (const step of plan) applyStep(queue, step);
}
