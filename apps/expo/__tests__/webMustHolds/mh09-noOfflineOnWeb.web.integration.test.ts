import * as React from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen } from '@testing-library/react-native';
import { asTrackId } from '@shared/catalog';
import { transientRetryOptions } from '@testing/transientRetryOptions';
import { createSessionLifecycle } from '@shared/session';
import { applyServerEvent, TestServices } from '@testing/test/services';
import { OfflineReconcileBridge } from '@features/offline';
import { readPinnedOwner } from '@testing/fakes/offline/pinnedOwner';
import { testAcquisition } from '@testing/fakes/download/testAcquisition';
import { testOffline } from '@testing/fakes/offline/testOffline';
import { noEventEffects } from '@testing/fakes/events/noEventEffects';
import { eventEffects } from '@/mobile/bridges/eventsToOffline';
import { testQueue } from '@testing/fakes/playback/testQueue';
import { FeaturePorts } from '@/mobile/wiring/FeaturePorts';
import { httpFeaturePorts } from '@testing/test/api';
import { SettingsScreenWithAccount } from '@testing/fakes/mobile/SettingsScreenWithAccount';
import { MemoryThemePreference } from '@testing/fakes/ui/MemoryThemePreference';

const INDEX_URI = 'file:///document/offline/pinned.json';

const { pinnedStore } = testOffline;
const lifecycle = createSessionLifecycle({ warn: () => undefined });

function newQueryClient(): QueryClient {
  return new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
}

describe('mh09: the pinned-store machinery never starts on web', () => {
  it('does not load the pinned index or run the download queue when unsupported', () => {
    let loaded: unknown;
    let working: boolean | undefined;
    jest.isolateModules(() => {
      require('expo-file-system').__fs.seedFile(
        INDEX_URI,
        JSON.stringify({ old: { trackId: 'old', status: 'failed' } }),
      );
      const { createOffline } = require('@features/offline');
      const { deviceFileStore } = require('@shared/files');
      const store = createOffline({
        port: { fetchAudioUrls: () => new Promise<never>(() => undefined) },
        now: () => 0,
        random: () => 0.5,
        onSignOut: lifecycle.onSignOut,
        onIdentityChange: lifecycle.onIdentityChange,
        fileStore: deviceFileStore,
      }).pinnedStore;
      loaded = { ...store.getState().entries };
      store.getState().pin(asTrackId('t1'));
      working = store.getState().isWorking;
    });

    expect(loaded).toEqual({});
    expect(working).toBe(false);
  });
});

describe('mh09: an identity change never claims pinned downloads on web', () => {
  it('does not claim pinned downloads for a signed-in user on web', () => {
    jest.isolateModules(() => {
      const { createOffline } = require('@features/offline');
      const { deviceFileStore } = require('@shared/files');
      createOffline({
        port: { fetchAudioUrls: () => new Promise<never>(() => undefined) },
        now: () => 0,
        random: () => 0.5,
        onSignOut: lifecycle.onSignOut,
        onIdentityChange: lifecycle.onIdentityChange,
        fileStore: deviceFileStore,
      });
    });
    lifecycle.notifyIdentityChange('user-a');

    expect(readPinnedOwner()).toBeNull();
  });
});

describe('mh09: an acquisition completing never restarts a stale pin on web', () => {
  it('leaves the stale download ready, never re-queued, on web', () => {
    pinnedStore.setState({
      entries: { t1: { trackId: asTrackId('t1'), status: 'ready', uri: 'file:///stale.mp3' } },
      queue: [],
      isWorking: false,
    });

    applyServerEvent(
      newQueryClient(),
      {
        id: '1',
        type: 'track_acquisition_completed',
        data: { track_id: 't1', audio_ref: 'ref-1' },
      },
      { ...noEventEffects, ...eventEffects(testOffline) },
    );

    expect(pinnedStore.getState().entries.t1?.status).toBe('ready');
  });
});

function ConnectedBridge() {
  const reconcile = pinnedStore((state) => state.reconcile);
  return React.createElement(OfflineReconcileBridge, { reconcile });
}

describe('mh09: the reconcile bridge does nothing on web', () => {
  it('leaves a ready entry whose file is missing unchanged on web', () => {
    pinnedStore.setState({
      entries: { t1: { trackId: asTrackId('t1'), status: 'ready', uri: 'file:///missing.mp3' } },
      queue: [],
      isWorking: true,
    });

    render(React.createElement(ConnectedBridge));

    expect(pinnedStore.getState().entries.t1?.status).toBe('ready');
  });
});

describe('mh09: the settings screen omits the offline downloads card on web', () => {
  it('renders no offline downloads card on web', () => {
    render(
      React.createElement(
        TestServices,
        null,
        React.createElement(
          QueryClientProvider,
          { client: newQueryClient() },
          React.createElement(
            FeaturePorts,
            {
              ports: httpFeaturePorts,
              offline: testOffline,
              acquisition: testAcquisition,
              queueStore: testQueue,
            },
            React.createElement(
              MemoryThemePreference,
              null,
              React.createElement(SettingsScreenWithAccount, {
                retryOptions: transientRetryOptions,
              }),
            ),
          ),
        ),
      ),
    );

    expect(screen.queryByTestId('settings-downloads-usage')).toBeNull();
  });
});
