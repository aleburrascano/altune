import React from 'react';
import { QueryClientProvider, type QueryClient } from '@tanstack/react-query';
import { createSearchStateStore } from '@features/discovery';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { TestServices } from '@testing/testServices';
import type { AppAuth } from '@shared/auth';
import { testAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { TestPlaybackPorts } from '@testing/fakes/player/TestPlaybackPorts';
import { testQueue } from '@testing/fakes/queue/testQueue';
import { MemoryThemePreference } from '@testing/fakes/ui/MemoryThemePreference';
import { FeaturePorts, httpFeaturePorts } from '@testing/fakes/mobile/featurePorts';

export function makeWrapper(queryClient: QueryClient, auth?: AppAuth) {
  const searchState = createSearchStateStore(() => () => undefined);
  return function Wrapper({ children }: { children: React.ReactNode }) {
    return (
      <TestServices auth={auth}>
        <QueryClientProvider client={queryClient}>
          <FeaturePorts
            ports={httpFeaturePorts}
            searchState={searchState}
            offline={testOffline}
            acquisition={testAcquisition}
            queueStore={testQueue}
          >
            <MemoryThemePreference>
              <TestPlaybackPorts>{children}</TestPlaybackPorts>
            </MemoryThemePreference>
          </FeaturePorts>
        </QueryClientProvider>
      </TestServices>
    );
  };
}
