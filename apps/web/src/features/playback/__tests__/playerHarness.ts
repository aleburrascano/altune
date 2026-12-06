import type { AudioUrl } from '@features/playback/core/audioUrls';
import type { QueueTrack } from '@features/playback/core/track';
import { libraryQueueTrack } from '@features/playback/core/track';
import type {
  AudioEngine,
  AudioStore,
  AudioUrlsPort,
  ConnectionWarmer,
  EngineEvent,
  PlayStartPayload,
  QueueStatePort,
  QueueToSave,
  SavedQueue,
  TelemetryPort,
} from '@features/playback/ports/playbackPorts';
import { createPlayer } from '@features/playback/shell/player';
import type { Player } from '@features/playback/ports/player';

const HOUR_MS = 3_600_000;
const START = 1_000_000;
const SEED = 7;

export interface FakeEngine extends AudioEngine {
  readonly loaded: string[];
  readonly seeks: number[];
  emit(event: EngineEvent): void;
}

export interface Harness {
  readonly player: Player;
  readonly engine: FakeEngine;
  readonly resolved: (readonly string[])[];
  readonly saved: QueueToSave[];
  readonly telemetry: PlayStartPayload[];
  readonly warmedOrigins: string[];
  readonly cached: Set<string>;
  readonly filled: string[];
  readonly clock: { at: number };
  readonly restore: { from: SavedQueue | null };
}

export function trackOf(id: string, overrides: Partial<QueueTrack> = {}): QueueTrack {
  return {
    ...libraryQueueTrack({
      trackId: id,
      title: `Title ${id}`,
      artist: 'Ada Artist',
      artworkUrl: null,
      durationSeconds: 200,
    }),
    ...overrides,
  };
}

function engineOf(): FakeEngine {
  const listeners = new Set<(event: EngineEvent) => void>();
  const loaded: string[] = [];
  const seeks: number[] = [];
  let position = 0;
  let sourced = false;
  return {
    loaded,
    seeks,
    emit: (event) => {
      if (event.type === 'time') position = event.positionMs;
      for (const listener of [...listeners]) listener(event);
    },
    load: ({ url }) => {
      loaded.push(url);
      sourced = true;
    },
    play: () => Promise.resolve(),
    pause: () => undefined,
    seek: (target) => {
      seeks.push(target);
      position = target;
    },
    release: () => {
      sourced = false;
    },
    positionMs: () => position,
    hasSource: () => sourced,
    listen: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
  };
}

export function harnessOf(): Harness {
  const engine = engineOf();
  const resolved: (readonly string[])[] = [];
  const saved: QueueToSave[] = [];
  const telemetry: PlayStartPayload[] = [];
  const warmedOrigins: string[] = [];
  const cached = new Set<string>();
  const filled: string[] = [];
  const clock = { at: START };
  const restore: Harness['restore'] = { from: null };
  const urls: AudioUrlsPort = {
    resolve: (ids) => {
      resolved.push(ids);
      const batch: AudioUrl[] = ids.map((trackId) => ({
        trackId,
        url: `https://audio.example/${trackId}.m4a`,
        expiresAt: clock.at + HOUR_MS,
      }));
      return Promise.resolve({ urls: batch, prefetchEnabled: true });
    },
  };
  const store: AudioStore = {
    ready: () => Promise.resolve(),
    has: (id) => cached.has(id),
    open: (id) => Promise.resolve({ url: `blob:${id}`, release: () => undefined }),
    fill: (id) => {
      filled.push(id);
      cached.add(id);
      return Promise.resolve();
    },
    clear: () => {
      cached.clear();
      return Promise.resolve();
    },
  };
  const queueState: QueueStatePort = {
    load: () => Promise.resolve(restore.from),
    save: (queue) => {
      saved.push(queue);
      return Promise.resolve();
    },
    libraryTracks: () => Promise.resolve({ tracks: [], truncated: false }),
  };
  const sink: TelemetryPort = {
    recordPlayStart: (payload) => {
      telemetry.push(payload);
      return Promise.resolve();
    },
  };
  const connection: ConnectionWarmer = {
    warm: (url) => {
      warmedOrigins.push(url);
    },
  };
  return {
    engine,
    resolved,
    saved,
    telemetry,
    warmedOrigins,
    cached,
    filled,
    clock,
    restore,
    player: createPlayer({
      engine,
      store,
      urls,
      queueState,
      telemetry: sink,
      connection,
      clock: { now: () => clock.at, newSeed: () => SEED },
      probes: { launchedAt: START, isSessionRenewing: () => false },
    }),
  };
}
