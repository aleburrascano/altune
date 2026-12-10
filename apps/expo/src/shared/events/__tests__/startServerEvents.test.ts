import { noEventEffects } from '@testing/fakes/events/noEventEffects';
import { QueryClient } from '@tanstack/react-query';

import type { EventEffects, ServerEvent } from '@shared/events';
import {
  startServerEvents,
  type AppForeground,
  type ServerEventsClientFactory,
} from '@shared/events/shell/startServerEvents';
import { onSignOut, runSignOutCleanups, testTrackCache } from '@testing/test/services';
import { playlistKeys } from '@shared/query';
import { testApiClient } from '@testing/test/api';

const EVENTS_ENDPOINT = /\/v1\/events$/;
const TWICE = 2;

interface FakeClient {
  url: string;
  getToken: () => Promise<string | null>;
  onEvent: (event: ServerEvent) => void;
  onError: (error: unknown) => void;
  connect: jest.Mock;
  disconnect: jest.Mock;
  dispose: jest.Mock;
}

interface FakeForeground extends AppForeground {
  emit(state: string): void;
}

function fakeForeground(): FakeForeground {
  let current = 'active';
  const listeners = new Set<(state: string) => void>();
  return {
    isActive: () => current === 'active',
    subscribe(listener) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
    emit(state) {
      current = state;
      [...listeners].forEach((listener) => listener(state));
    },
  };
}

interface Started {
  clients: FakeClient[];
  warnings: [string, unknown][];
  foreground: FakeForeground;
  stop: () => void;
  client(index: number): FakeClient;
}

let running: (() => void) | null = null;

interface StartOptions {
  readonly cache?: QueryClient;
  readonly getToken?: () => Promise<string | null>;
  readonly effects?: EventEffects;
}

function start({
  cache = new QueryClient(),
  getToken = async () => 'token-1',
  effects = noEventEffects,
}: StartOptions = {}): Started {
  const clients: FakeClient[] = [];
  const warnings: [string, unknown][] = [];
  const foreground = fakeForeground();
  function createClient(...[url, token, onEvent, onError]: Parameters<ServerEventsClientFactory>) {
    const client: FakeClient = {
      url,
      getToken: token,
      onEvent,
      onError,
      connect: jest.fn(),
      disconnect: jest.fn(),
      dispose: jest.fn(),
    };
    clients.push(client);
    return client;
  }
  const stop = startServerEvents({
    cache,
    eventsUrl: testApiClient.url('/v1/events'),
    createClient,
    getToken,
    foreground,
    onSignOut,
    warn: (message, detail) => warnings.push([message, detail]),
    effects,
    trackCache: testTrackCache,
  });
  running = stop;
  function client(index: number): FakeClient {
    const found = clients[index];
    if (!found) throw new Error(`no fake client at index ${index}`);
    return found;
  }
  return { clients, warnings, foreground, stop, client };
}

function stop(started: Started): void {
  started.stop();
  running = null;
}

afterEach(() => {
  running?.();
  running = null;
});

describe('startServerEvents', () => {
  it('hands the effects it was given to the handler of a completed acquisition', () => {
    const audioReplaced = jest.fn();
    const { client } = start({ effects: { ...noEventEffects, audioReplaced } });

    client(0).onEvent({
      id: '1',
      type: 'track_acquisition_completed',
      data: { track_id: 't1', audio_ref: 'ref-1' },
    });

    expect(audioReplaced).toHaveBeenCalledWith('t1');
  });

  it('connects a single client to the events endpoint', () => {
    const { clients, client } = start();

    expect(clients).toHaveLength(1);
    expect(client(0).url).toMatch(EVENTS_ENDPOINT);
    expect(client(0).connect).toHaveBeenCalledTimes(1);
  });

  it('applies a received resync event to the cache, marking its cached playlists stale', () => {
    const cache = new QueryClient();
    cache.setQueryData(playlistKeys.list, [{ id: 'playlist-1' }]);
    const { client, warnings } = start({ cache });

    client(0).onEvent({ id: '1', type: 'resync', data: {} });

    expect(cache.getQueryState(playlistKeys.list)?.isInvalidated).toBe(true);
    expect(warnings).toEqual([]);
  });

  it('warns with the captured type on every unrecognized event, not only the first', () => {
    const { client, warnings } = start();

    client(0).onEvent({ id: '1', type: 'mystery_event', data: {} });
    client(0).onEvent({ id: '2', type: 'mystery_event', data: {} });
    client(0).onEvent({ id: '3', type: 'another_future_event', data: {} });

    expect(warnings).toEqual([
      ['[sse] unrecognized event type', { type: 'mystery_event' }],
      ['[sse] unrecognized event type', { type: 'mystery_event' }],
      ['[sse] unrecognized event type', { type: 'another_future_event' }],
    ]);
  });

  it('warns about a transport error without touching the cache', () => {
    const cache = new QueryClient();
    cache.setQueryData(playlistKeys.list, [{ id: 'playlist-1' }]);
    const { client, warnings } = start({ cache });
    const error = new Error('boom');

    expect(() => client(0).onError(error)).not.toThrow();

    expect(warnings).toEqual([['[sse]', error]]);
    expect(cache.getQueryState(playlistKeys.list)?.isInvalidated).toBe(false);
    expect(cache.getQueryData(playlistKeys.list)).toEqual([{ id: 'playlist-1' }]);
  });

  it('disconnects when the app goes to the background', () => {
    const { client, foreground } = start();

    foreground.emit('background');

    expect(client(0).disconnect).toHaveBeenCalledTimes(1);
    expect(client(0).connect).toHaveBeenCalledTimes(1);
  });

  it('disconnects on any non-active state, not only background', () => {
    const { client, foreground } = start();

    foreground.emit('inactive');

    expect(client(0).disconnect).toHaveBeenCalledTimes(1);
  });

  it('reconnects when the app returns to active', () => {
    const { client, foreground } = start();

    foreground.emit('background');
    foreground.emit('active');

    expect(client(0).connect).toHaveBeenCalledTimes(TWICE);
  });

  it('disposes the client and stops reacting to app state changes once stopped', () => {
    const started = start();

    stop(started);
    expect(started.client(0).dispose).toHaveBeenCalledTimes(1);

    started.foreground.emit('background');

    expect(started.client(0).disconnect).not.toHaveBeenCalled();
  });

  describe('identity changes', () => {
    it('disposes the stream the previous user opened and connects a fresh one', () => {
      const { clients, client } = start();

      runSignOutCleanups();

      expect(client(0).dispose).toHaveBeenCalledTimes(1);
      expect(clients).toHaveLength(TWICE);
      expect(client(1).connect).toHaveBeenCalledTimes(1);
    });

    it('opens the fresh stream without connecting while the app is in the background', () => {
      const { clients, client, foreground } = start();
      foreground.emit('background');

      runSignOutCleanups();

      expect(clients).toHaveLength(TWICE);
      expect(client(1).connect).not.toHaveBeenCalled();
    });

    it('stops opening streams for identity changes once stopped', () => {
      const started = start();

      stop(started);
      runSignOutCleanups();

      expect(started.clients).toHaveLength(1);
    });
  });

  describe('token resolution passed to the transport', () => {
    it('resolves the token the app looks up', async () => {
      const { client } = start({ getToken: async () => 'token-abc' });

      await expect(client(0).getToken()).resolves.toBe('token-abc');
    });

    it('resolves null when there is no active session', async () => {
      const { client } = start({ getToken: async () => null });

      await expect(client(0).getToken()).resolves.toBeNull();
    });

    it('resolves null rather than rejecting when the lookup fails', async () => {
      const { client } = start({ getToken: () => Promise.reject(new Error('network down')) });

      await expect(client(0).getToken()).resolves.toBeNull();
    });
  });
});
