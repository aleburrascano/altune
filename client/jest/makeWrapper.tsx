import React from 'react';
import { QueryClientProvider, type QueryClient } from '@tanstack/react-query';
import { createSearchStateStore } from '@features/discovery';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { testAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { testPlayers } from '@testing/fakes/player/testPlayers';
import { testQueue } from '@testing/fakes/queue/testQueue';
import { testQueues } from '@testing/fakes/queue/testQueues';
import { FeaturePorts, httpFeaturePorts } from '@testing/fakes/mobile/featurePorts';

export function makeWrapper(queryClient: QueryClient) {
  const searchState = createSearchStateStore(() => () => undefined);
  return function Wrapper({ children }: { children: React.ReactNode }) {
    return (
      <QueryClientProvider client={queryClient}>
        <FeaturePorts
          ports={httpFeaturePorts}
          searchState={searchState}
          offline={testOffline}
          acquisition={testAcquisition}
          players={testPlayers()}
          queues={testQueues()}
          queueStore={testQueue}
        >
          {children}
        </FeaturePorts>
      </QueryClientProvider>
    );
  };
}
