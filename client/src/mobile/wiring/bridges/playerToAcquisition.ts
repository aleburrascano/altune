import type { Acquisition } from '@features/acquisition';
import type { AudioReplacements } from '@features/player';

export function playerAudioReplacements(acquisition: Acquisition): AudioReplacements {
  return { subscribe: (listener) => acquisition.audioReplaced.subscribe(listener) };
}
