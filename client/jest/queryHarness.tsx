import React from 'react';
import { QueryClient, QueryClientProvider, notifyManager } from '@tanstack/react-query';
import { act } from '@testing-library/react-native';

import type { AcquisitionPort } from '@features/acquisition';
import { testAcquisition, testDetailAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/acquisition/TestAcquisitionProvider';
import { makeIdlePlayback } from '@testing/factories';
import { testDetailPlayer, testPlayers } from '@testing/fakes/player/testPlayers';
import { testDetailQueue, testQueues } from '@testing/fakes/queue/testQueues';
import { testQueue } from '@testing/fakes/queue/testQueue';
import { TestQueueProvider } from '@testing/fakes/queue/TestQueueProvider';

import { DetailProvider, type DetailPort } from '@features/detail';
import { recordWarnings, type RecordingDetailPort } from '@testing/fakes/detail/inMemoryDetailPort';
import { createSearchStateStore } from '@features/discovery';
import {
  FeaturePorts,
  httpFeaturePorts,
  type FeaturePortSet,
} from '@testing/fakes/mobile/featurePorts';
import { testOffline } from '@testing/fakes/offline/testOffline';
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
  const players = testPlayers(playback);
  const queues = testQueues(playback);
  return function Wrapper({ children }: { children: React.ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <FeaturePorts
          ports={ports}
          searchState={searchState}
          offline={testOffline}
          acquisition={testAcquisition}
          players={players}
          queues={queues}
          queueStore={testQueue}
        >
          {children}
        </FeaturePorts>
      </QueryClientProvider>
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
    const detail = (
      <TestQueueProvider>
        <DetailProvider
          playlistSheet={detailPlaylistSheet}
          port={ports.detail}
          acquisition={testDetailAcquisition}
          player={testDetailPlayer(idlePlayback)}
          queue={testDetailQueue(idlePlayback)}
        >
          {children}
        </DetailProvider>
      </TestQueueProvider>
    );
    return (
      <QueryClientProvider client={client}>
        <TestAcquisitionProvider port={ports.acquisition ?? httpFeaturePorts.acquisition}>
          {detail}
        </TestAcquisitionProvider>
      </QueryClientProvider>
    );
  };
}

export { signInTestUser } from '@testing/signInTestUser';
