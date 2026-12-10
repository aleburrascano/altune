import type { ReactElement, ReactNode } from 'react';

import { DetailPlaybackProvider, DiscoveryPlaybackProvider } from '@features/search';
import { LibraryPlaybackProvider } from '@features/library';
import { usePlayback, useQueuePlayback } from '@features/playback';

interface PlaybackPortsProps {
  children: ReactNode;
}

export function PlaybackPorts({ children }: PlaybackPortsProps): ReactElement {
  const playback = usePlayback();
  const queue = useQueuePlayback(playback);
  return (
    <DetailPlaybackProvider playback={playback} queue={queue}>
      <LibraryPlaybackProvider playback={playback} queue={queue}>
        <DiscoveryPlaybackProvider playback={playback}>{children}</DiscoveryPlaybackProvider>
      </LibraryPlaybackProvider>
    </DetailPlaybackProvider>
  );
}
