import type { TrackId } from '@shared/catalog';
import { warn } from '@shared/log';

type Listener = (trackId: TrackId) => void;

export interface AudioReplaced {
  subscribe(listener: Listener): () => void;
  notify(trackId: TrackId): void;
}

export function createAudioReplaced(): AudioReplaced {
  const listeners = new Set<Listener>();
  return {
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    notify: (trackId) => {
      for (const listener of listeners) {
        try {
          listener(trackId);
        } catch (error) {
          warn(`[acquisition] an audio-cache invalidator failed for track ${trackId}`, error);
        }
      }
    },
  };
}
