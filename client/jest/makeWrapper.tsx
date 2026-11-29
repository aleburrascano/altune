import React from 'react';
import { QueryClientProvider, type QueryClient } from '@tanstack/react-query';
import { createSearchStateStore } from '@features/discovery';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { FeaturePorts, httpFeaturePorts } from '@/mobile';

export function makeWrapper(queryClient: QueryClient) {
  const searchState = createSearchStateStore(() => () => undefined);
  return function Wrapper({ children }: { children: React.ReactNode }) {
    return (
      <QueryClientProvider client={queryClient}>
        <FeaturePorts ports={httpFeaturePorts} searchState={searchState} offline={testOffline}>
          {children}
        </FeaturePorts>
      </QueryClientProvider>
    );
  };
}
