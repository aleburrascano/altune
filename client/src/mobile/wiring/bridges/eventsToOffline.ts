import type { EventEffects } from '@shared/events';
import type { Offline } from '@features/offline';

export function eventEffects(offline: Offline): Pick<EventEffects, 'audioReplaced'> {
  return {
    audioReplaced: (trackId) => {
      if (offline.supported) offline.repinIfPinned(trackId);
    },
  };
}
