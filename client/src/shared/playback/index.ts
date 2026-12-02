import type { QueuePlaybackControls, QueueTransport } from '@shared/catalog';
import { useQueueStore } from '@shared/playback/shell/queueStore';
import { useQueuePlaybackOn } from '@shared/playback/view/useQueuePlayback';

export { identityOrder } from '@shared/playback/core/queueOrder';
export type { RepeatMode } from '@shared/playback/core/queueOrder';
export { orderedQueueTracks } from '@shared/playback/core/queueStore';
export type { QueueStore } from '@shared/playback/core/queueStore';
export { useQueueStore };

export function useQueuePlayback(transport: QueueTransport): QueuePlaybackControls {
  return useQueuePlaybackOn(transport, useQueueStore);
}
