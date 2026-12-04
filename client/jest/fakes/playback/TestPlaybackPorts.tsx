import type { ReactElement, ReactNode } from 'react';

import { DetailPlaybackProvider } from '@features/search';
import { DiscoveryPlaybackProvider } from '@features/search';
import { LibraryPlaybackProvider } from '@features/library';
import { useQueuePlayback } from '@features/playback';
import { makeIdlePlayback } from '@testing/factories';
import { TestQueueProvider } from '@testing/fakes/playback/TestQueueProvider';

type Playback = ReturnType<typeof makeIdlePlayback>;

interface TestPlaybackPortsProps {
  playback?: Playback;
  children: ReactNode;
}

function FeaturePlayback({ playback, children }: Required<TestPlaybackPortsProps>): ReactElement {
  const queue = useQueuePlayback(playback);
  return (
    <DetailPlaybackProvider playback={playback} queue={queue}>
      <LibraryPlaybackProvider playback={playback} queue={queue}>
        <DiscoveryPlaybackProvider playback={playback}>{children}</DiscoveryPlaybackProvider>
      </LibraryPlaybackProvider>
    </DetailPlaybackProvider>
  );
}

export function TestPlaybackPorts({ playback, children }: TestPlaybackPortsProps): ReactElement {
  return (
    <TestQueueProvider>
      <FeaturePlayback playback={playback ?? makeIdlePlayback()}>{children}</FeaturePlayback>
    </TestQueueProvider>
  );
}
