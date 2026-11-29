import type { EventEffects } from '@shared/events';
import type { Offline } from '@features/offline';

export function eventEffects(offline: Offline): EventEffects {
  return {
    audioReplaced: (trackId) => {
      if (offline.supported) offline.repinIfPinned(trackId);
    },
  };
}
