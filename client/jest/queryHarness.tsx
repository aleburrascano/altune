import React from 'react';
import { QueryClient, QueryClientProvider, notifyManager } from '@tanstack/react-query';
import { act } from '@testing-library/react-native';

import type { AcquisitionPort } from '@features/acquisition';
import { testAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/acquisition/TestAcquisitionProvider';
import { makeIdlePlayback } from '@testing/factories';
import { TestPlaybackPorts } from '@testing/fakes/player/TestPlaybackPorts';
import { testQueue } from '@testing/fakes/queue/testQueue';
import { detailAcquisition } from '@/mobile/bridges/detailToAcquisition';

import { DetailProvider, type DetailPort } from '@features/detail';
import { recordWarnings, type RecordingDetailPort } from '@testing/fakes/detail/inMemoryDetailPort';
import { createSearchStateStore } from '@features/discovery';
import {
  FeaturePorts,
  httpFeaturePorts,
  type FeaturePortSet,
} from '@testing/fakes/mobile/featurePorts';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { testLifecycle, TestServices } from '@testing/testServices';
import { detailPlaylistSheet } from '@testing/fakes/mobile/playlistBridges';

function deliverInsideAct(callback: () => void): void {
  act(callback);
}

notifyManager.setNotifyFunction(deliverInsideAct);
notifyManager.setBatchNotifyFunction(deliverInsideAct);

export const idlePlayback = makeIdlePlayback();

export function createTestQueryClient({ mutations = false }: { mutations?: boolean } = {}) {
  return new QueryClient({
    defaultOptions: mutations
      ? { queries: { retry: false }, mutations: { retry: false } }
      : { queries: { retry: false } },
  });
}

export type RecordingFeaturePorts = FeaturePortSet & { detail: RecordingDetailPort };

export function createRecordingPorts(): RecordingFeaturePorts {
  return { ...httpFeaturePorts, detail: recordWarnings(httpFeaturePorts.detail) };
}

export function createWrapper(
  client: QueryClient,
  ports: FeaturePortSet = httpFeaturePorts,
  playback: typeof idlePlayback = idlePlayback,
) {
  const searchState = createSearchStateStore(() => () => undefined);
  return function Wrapper({ children }: { children: React.ReactNode }) {
    return (
      <TestServices>
        <QueryClientProvider client={client}>
          <FeaturePorts
            ports={ports}
            searchState={searchState}
            offline={testOffline}
            acquisition={testAcquisition}
            queueStore={testQueue}
          >
            <TestPlaybackPorts playback={playback}>{children}</TestPlaybackPorts>
          </FeaturePorts>
        </QueryClientProvider>
      </TestServices>
    );
  };
}

export function createPlaybackWrapper(
  client: QueryClient,
  playback: typeof idlePlayback = idlePlayback,
  ports: FeaturePortSet = httpFeaturePorts,
) {
  return createWrapper(client, ports, playback);
}

export function createPortWrapper(
  client: QueryClient,
  ports: { detail: DetailPort; acquisition?: AcquisitionPort },
) {
  return function Wrapper({ children }: { children: React.ReactNode }) {
    const acquisitionPort = ports.acquisition ?? httpFeaturePorts.acquisition;
    return (
      <TestServices>
        <QueryClientProvider client={client}>
          <TestAcquisitionProvider>
            <DetailProvider
              playlistSheet={detailPlaylistSheet}
              port={ports.detail}
              acquisition={detailAcquisition(testAcquisition, acquisitionPort, testLifecycle)}
            >
              <TestPlaybackPorts playback={idlePlayback}>{children}</TestPlaybackPorts>
            </DetailProvider>
          </TestAcquisitionProvider>
        </QueryClientProvider>
      </TestServices>
    );
  };
}

export { signInTestUser } from '@testing/signInTestUser';
