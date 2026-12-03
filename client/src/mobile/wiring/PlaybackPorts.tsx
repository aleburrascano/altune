import type { ReactElement, ReactNode } from 'react';

import { DetailPlaybackProvider } from '@features/detail';
import { DiscoveryPlaybackProvider } from '@features/discovery';
import { LibraryPlaybackProvider } from '@features/library';
import { usePlayback } from '@features/player';
import { useQueuePlayback } from '@features/queue';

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
