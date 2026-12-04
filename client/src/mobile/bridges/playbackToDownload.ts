import type { Acquisition } from '@features/download';
import type { AudioReplacements } from '@features/playback';

export function playerAudioReplacements(acquisition: Acquisition): AudioReplacements {
  return { subscribe: (listener) => acquisition.audioReplaced.subscribe(listener) };
}
