import type { PlayRequest } from '@features/search/ports/searchPorts';
import { useSearchPorts } from '@features/search/view/SearchProvider';
import { useState } from 'react';

export interface PlaybackControl {
  play(request: PlayRequest): void;
  notice: string | null;
}

export function usePlayback(): PlaybackControl {
  const { playback } = useSearchPorts();
  const [notice, setNotice] = useState<string | null>(null);
  return {
    play: (request) => {
      setNotice(playback.play(request).notice);
    },
    notice,
  };
}
