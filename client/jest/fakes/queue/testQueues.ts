import type { DetailQueue } from '@features/detail';
import type { LibraryQueue } from '@features/library';
import { useQueuePlayback } from '@testing/fakes/queue/testQueueStore';
import { makeIdlePlayback } from '@testing/factories';

type Playback = ReturnType<typeof makeIdlePlayback>;

export function testLibraryQueue(playback: Playback = makeIdlePlayback()): LibraryQueue {
  return {
    useQueuePlayback: function useTestQueue() {
      return useQueuePlayback(playback);
    },
  };
}

export function testDetailQueue(playback: Playback = makeIdlePlayback()): DetailQueue {
  return {
    useQueuePlayback: function useTestQueue() {
      return useQueuePlayback(playback);
    },
  };
}

export function testQueues(playback: Playback = makeIdlePlayback()) {
  return {
    library: testLibraryQueue(playback),
    detail: testDetailQueue(playback),
  };
}
