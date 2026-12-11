import type { QueueTrack } from '@features/playback/core/track';
import type { AudioStore } from '@features/playback/ports/playbackPorts';
import type { UrlBook } from '@features/playback/shell/urlBook';
import { isAbort } from '@shared/failure';
import { warn } from '@shared/log';

export interface FastStart {
  afterPlaying(current: QueueTrack | null, next: QueueTrack | null): void;
  cancel(): void;
}

export interface FastStartDeps {
  readonly book: UrlBook;
  readonly store: AudioStore;
}

export function createFastStart({ book, store }: FastStartDeps): FastStart {
  let chain: Promise<void> = Promise.resolve();
  let controller = new AbortController();
  const queued = new Set<string>();

  async function runFill(trackId: string, signal: AbortSignal): Promise<void> {
    try {
      if (!signal.aborted && !store.has(trackId)) await store.fill(trackId, signal);
    } catch (error) {
      if (!isAbort(error)) warn('[playback] could not keep a track on this device', error);
    } finally {
      queued.delete(trackId);
    }
  }

  function enqueueFill(trackId: string): void {
    if (queued.has(trackId) || store.has(trackId)) return;
    queued.add(trackId);
    const { signal } = controller;
    chain = chain.then(() => runFill(trackId, signal));
  }

  return {
    afterPlaying: (current, next) => {
      const currentId = current?.trackId ?? null;
      const nextId = next?.trackId ?? null;
      if (nextId !== null) book.warm([nextId]);
      if (!book.allowsPrefetch()) return;
      if (currentId !== null) enqueueFill(currentId);
      if (nextId !== null) enqueueFill(nextId);
    },
    cancel: () => {
      controller.abort();
      controller = new AbortController();
      queued.clear();
    },
  };
}
