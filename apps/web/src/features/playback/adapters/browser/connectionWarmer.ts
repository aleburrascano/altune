import { originOf } from '@features/playback/core/audioUrls';
import type { ConnectionWarmer } from '@features/playback/ports/playbackPorts';

export function createPreconnectWarmer(head: HTMLHeadElement): ConnectionWarmer {
  const warmed = new Set<string>();
  return {
    warm: (url) => {
      const origin = originOf(url);
      if (origin === null || warmed.has(origin)) return;
      warmed.add(origin);
      const link = head.ownerDocument.createElement('link');
      link.rel = 'preconnect';
      link.href = origin;
      head.append(link);
    },
  };
}
