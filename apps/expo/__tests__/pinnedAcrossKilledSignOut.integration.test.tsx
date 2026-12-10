import type { ReactNode } from 'react';
import type * as React from 'react';
import type { Session } from '@testing/typedDoubles';
import { rawSession } from '@testing/typedDoubles';
import type * as ReactQuery from '@tanstack/react-query';
import type * as RenderTesting from '@testing-library/react-native/pure';

import type * as AuthDoor from '@shared/auth';
import type * as SessionDoor from '@shared/session';
import { asTrackId } from '@shared/catalog';
import type { Offline } from '@features/offline';
import { scriptedAuth } from '@testing/scriptedAuth';

const { __http, fakeFetch } = require('@testing/doubles/fetch.js');

describe('pinned downloads across a killed sign-out', () => {
  interface FsDouble {
    seedFile(uri: string, contents: string): void;
    readFile(uri: string): string | undefined;
    allFiles(): Record<string, string>;
  }

  interface App {
    react: typeof React;
    query: typeof ReactQuery;
    testing: typeof RenderTesting;
    auth: typeof AuthDoor;
    session: typeof SessionDoor;
    lifecycle: SessionDoor.SessionLifecycle;
    pinned: Offline;
  }

  let signedInAuth: AuthDoor.AppAuth['auth'] | null = null;

  const apiAuth = {
    getSession() {
      if (signedInAuth === null) throw new Error('no user signed in yet');
      return signedInAuth.getSession();
    },
  };

  const USER_A = 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa';
  const USER_B = 'bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb';
  const AUDIO_URI = 'file:///document/offline-audio/t1.mp3';
  const INDEX_URI = 'file:///document/offline/pinned.json';

  function currentFs(): FsDouble {
    const { __fs }: { __fs: FsDouble } = require('expo-file-system');
    return __fs;
  }

  function sessionFor(userId: string): Session {
    return rawSession({
      access_token: `token-${userId}`,
      refresh_token: `refresh-${userId}`,
      expires_in: 3600,
      token_type: 'bearer',
      user: { id: userId },
    });
  }

  function createOfflineOver(lifecycle: SessionDoor.SessionLifecycle): Offline {
    const { deviceFileStore } = require('@shared/files');
    const { createOffline, createHttpOfflinePort } = require('@features/offline');
    const { createApiClient, createAudioApi } = require('@shared/apiClient');
    const { createSessionExpiry } = require('@shared/auth');
    const { systemRandom } = require('@shared/id');
    const { monotonicNow } = require('@shared/timing');
    const { testDevice } = require('@testing/test/device');
    const client = createApiClient({
      baseUrl: 'http://127.0.0.1:8000',
      fetch: fakeFetch,
      random: systemRandom,
      auth: apiAuth,
      expiry: createSessionExpiry(lifecycle),
      device: testDevice,
    });
    const { createAppTelemetry } = require('@shared/telemetry');
    const { memoryOutboxStore } = require('@testing/fakes/telemetry/memoryOutbox');
    const { sendTestTelemetry } = require('@testing/test/api');
    const telemetry = createAppTelemetry({
      store: memoryOutboxStore(),
      send: sendTestTelemetry,
      session: lifecycle,
      appVersion: testDevice.appVersion,
    });
    return createOffline({
      telemetry,
      port: createHttpOfflinePort({ audio: createAudioApi(client) }),
      now: monotonicNow,
      random: systemRandom,
      onSignOut: lifecycle.onSignOut,
      onIdentityChange: lifecycle.onIdentityChange,
      fileStore: deviceFileStore,
    });
  }

  function bootApp(): App {
    const session: typeof SessionDoor = require('@shared/session');
    const lifecycle = session.createSessionLifecycle({ warn: () => undefined });
    const app: App = {
      react: require('react'),
      query: require('@tanstack/react-query'),
      testing: require('@testing-library/react-native/pure'),
      auth: require('@shared/auth'),
      session,
      lifecycle,
      pinned: createOfflineOver(lifecycle),
    };
    return app;
  }

  function killAndRelaunch(): App {
    const snapshot = currentFs().allFiles();
    jest.resetModules();
    const fs = currentFs();
    for (const [uri, contents] of Object.entries(snapshot)) fs.seedFile(uri, contents);
    return bootApp();
  }

  async function signIn(app: App, userId: string): Promise<() => void> {
    const scripted = scriptedAuth(sessionFor(userId));
    signedInAuth = scripted.appAuth.auth;
    const client = new app.query.QueryClient();
    const expiry = app.auth.createSessionExpiry(app.lifecycle);
    const wrapper = ({ children }: { children: ReactNode }) =>
      app.react.createElement(
        app.session.SessionLifecycleProvider,
        { lifecycle: app.lifecycle },
        app.react.createElement(
          app.auth.AuthProvider,
          { source: scripted.appAuth.source, expiry },
          app.react.createElement(app.query.QueryClientProvider, { client }, children),
        ),
      );
    const hook = app.testing.renderHook(() => app.auth.useSession(), { wrapper });
    await app.testing.waitFor(() => expect(hook.result.current.status).toBe('signed-in'));
    return hook.unmount;
  }

  async function pinAsReady(app: App, trackId: string): Promise<void> {
    __http.reply('POST /v1/audio-urls', {
      status: 200,
      json: {
        urls: [{ track_id: trackId, url: `https://cdn.example.com/${trackId}.mp3`, version: 'v1' }],
      },
    });
    app.pinned.pinnedStore.getState().pin(asTrackId(trackId));
    await app.testing.waitFor(() =>
      expect(app.pinned.pinnedStore.getState().entries[trackId]?.status).toBe('ready'),
    );
  }

  beforeEach(() => {
    jest.resetModules();
  });

  describe('pinned downloads never cross accounts after a killed sign-out', () => {
    it('B signing in after A was killed mid sign-out sees and plays none of A downloads', async () => {
      const first = bootApp();
      const unmountA = await signIn(first, USER_A);
      await pinAsReady(first, 't1');
      unmountA();
      expect(currentFs().readFile(AUDIO_URI)).toBeDefined();

      const second = killAndRelaunch();
      expect(second.pinned.pinnedStore.getState().entries['t1']).toBeDefined();

      const unmountB = await signIn(second, USER_B);

      expect(second.pinned.pinnedStore.getState().entries).toEqual({});
      expect(second.pinned.resolvePinnedUri(asTrackId('t1'))).toBeUndefined();
      expect(second.pinned.pinnedBytes()).toBe(0);
      expect(currentFs().allFiles()[AUDIO_URI]).toBeUndefined();
      expect(JSON.parse(currentFs().readFile(INDEX_URI) ?? 'null')).toEqual({
        schemaVersion: 1,
        entries: {},
      });
      unmountB();

      const third = killAndRelaunch();
      expect(third.pinned.pinnedStore.getState().entries).toEqual({});
    });

    it('A relaunching into their own session keeps their downloads', async () => {
      const first = bootApp();
      const unmountA = await signIn(first, USER_A);
      await pinAsReady(first, 't1');
      unmountA();

      const second = killAndRelaunch();
      const unmountAgain = await signIn(second, USER_A);

      expect(second.pinned.resolvePinnedUri(asTrackId('t1'))).toBe(AUDIO_URI);
      expect(currentFs().readFile(AUDIO_URI)).toBeDefined();
      unmountAgain();
    });

    it('downloads of unknown owner (written before ownership was recorded) are cleared, not adopted', async () => {
      const fs = currentFs();
      fs.seedFile(AUDIO_URI, 'audio-bytes');
      fs.seedFile(
        INDEX_URI,
        JSON.stringify({ t1: { trackId: 't1', status: 'ready', uri: AUDIO_URI } }),
      );
      const app = killAndRelaunch();

      const unmountB = await signIn(app, USER_B);

      expect(app.pinned.resolvePinnedUri(asTrackId('t1'))).toBeUndefined();
      expect(currentFs().allFiles()[AUDIO_URI]).toBeUndefined();
      unmountB();
    });
  });
});
