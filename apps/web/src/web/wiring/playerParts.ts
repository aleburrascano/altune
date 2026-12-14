import type { AudioCacheStorage, JourneyPort, Player } from '@features/playback';
import {
  bindMediaSession,
  createAudioStore,
  createBrowserTimers,
  createHtmlAudioEngine,
  createHttpAudioFetch,
  createHttpAudioRecoveryPort,
  createHttpAudioUrlsPort,
  createHttpQueueStatePort,
  createHttpTelemetryPort,
  createPlayer,
  createPreconnectWarmer,
} from '@features/playback';
import type { ApiClient } from '@shared/apiClient';
import { warn } from '@shared/log';
import { monotonicNow, wallNow } from '@shared/timing';

function cacheStorageOf(scope: Window): AudioCacheStorage | null {
  return 'caches' in scope ? scope.caches : null;
}

async function quotaOf(scope: Window): Promise<number | null> {
  try {
    const estimate = await scope.navigator.storage.estimate();
    return estimate.quota ?? null;
  } catch (error) {
    warn('[playback] could not read the storage quota', error);
    return null;
  }
}

function seedOf(scope: Window): number {
  const seed = new Uint32Array(1);
  scope.crypto.getRandomValues(seed);
  return seed[0] ?? 1;
}

export interface PlayerHost {
  readonly scope: Window;
  readonly journeys: JourneyPort;
}

export function createAppPlayer(host: PlayerHost, client: ApiClient): Player {
  const { scope, journeys } = host;
  const audio = new Audio();
  const player = createPlayer({
    engine: createHtmlAudioEngine(audio),
    store: createAudioStore({
      storage: cacheStorageOf(scope),
      fetchAudio: createHttpAudioFetch(client),
      objectUrls: {
        create: (blob) => URL.createObjectURL(blob),
        revoke: (url) => {
          URL.revokeObjectURL(url);
        },
      },
      quotaBytes: () => quotaOf(scope),
      now: wallNow,
    }),
    urls: createHttpAudioUrlsPort(client),
    recovery: createHttpAudioRecoveryPort(client),
    queueState: createHttpQueueStatePort(client),
    telemetry: createHttpTelemetryPort(client, wallNow, () => crypto.randomUUID()),
    connection: createPreconnectWarmer(scope.document.head),
    clock: { now: wallNow, monotonicNow, newSeed: () => seedOf(scope) },
    probes: {
      launchedAt: monotonicNow(),
      isSessionRenewing: () => false,
      isOnline: () => scope.navigator.onLine,
    },
    timers: createBrowserTimers(),
    journeys,
  });
  if ('mediaSession' in scope.navigator) {
    bindMediaSession(
      scope.navigator.mediaSession,
      { create: (init) => new MediaMetadata(init) },
      player,
    );
  }
  scope.document.addEventListener('visibilitychange', () => {
    if (scope.document.visibilityState === 'hidden') player.flush();
  });
  return player;
}
