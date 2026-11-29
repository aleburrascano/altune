import React from 'react';
import { QueryClient, QueryClientProvider, notifyManager } from '@tanstack/react-query';
import { act } from '@testing-library/react-native';

import type { AcquisitionPort } from '@features/acquisition';
import { testAcquisition, testDetailAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/acquisition/TestAcquisitionProvider';
import type { PlaybackContextValue } from '@shared/playback';
import { makeIdlePlayback } from '@testing/factories';
import { PlaybackContext } from '@shared/playback';

import { DetailProvider } from '@features/detail';
import { recordWarnings } from '@testing/fakes/detail/inMemoryDetailPort';
import type { DetailPort } from '@features/detail';
import type { RecordingDetailPort } from '@testing/fakes/detail/inMemoryDetailPort';
import { createSearchStateStore } from '@features/discovery';
import { FeaturePorts, httpFeaturePorts, type FeaturePortSet } from '@/mobile';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { detailPlaylistSheet } from '@testing/fakes/playlists/testPlaylists';

interface WrapperProps {
  children: React.ReactNode;
}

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

export function createWrapper(client: QueryClient, ports: FeaturePortSet = httpFeaturePorts) {
  const searchState = createSearchStateStore(() => () => undefined);
  return function Wrapper({ children }: { children: React.ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        <FeaturePorts
          ports={ports}
          searchState={searchState}
          offline={testOffline}
          acquisition={testAcquisition}
        >
          {children}
        </FeaturePorts>
      </QueryClientProvider>
    );
  };
}

export function createPlaybackWrapper(
  client: QueryClient,
  playback: PlaybackContextValue = idlePlayback,
  ports: FeaturePortSet = httpFeaturePorts,
) {
  const Base = createWrapper(client, ports);
  return function Wrapper({ children }: WrapperProps) {
    return (
      <PlaybackContext.Provider value={playback}>
        <Base>{children}</Base>
      </PlaybackContext.Provider>
    );
  };
}

export function createPortWrapper(
  client: QueryClient,
  ports: { detail: DetailPort; acquisition?: AcquisitionPort },
) {
  return function Wrapper({ children }: { children: React.ReactNode }) {
    const detail = (
      <DetailProvider
        playlistSheet={detailPlaylistSheet}
        port={ports.detail}
        acquisition={testDetailAcquisition}
      >
        {children}
      </DetailProvider>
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
