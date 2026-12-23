import type { AudioUrl } from '@features/playback/core/audioUrls';
import type { QueueTrack } from '@features/playback/core/track';
import { libraryQueueTrack } from '@features/playback/core/track';
import type {
  AudioEngine,
  AudioRecoveryPort,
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
import type { Player } from '@features/playback/ports/player';
import { createPlayer } from '@features/playback/shell/player';
import type { Scheduler } from '@shared/lifetime';
import type { ClientEvent, Journey } from '@shared/telemetry';

const HOUR_MS = 3_600_000;
const START = 1_000_000;
const SEED = 7;

interface Scheduled {
  readonly at: number;
  readonly run: () => void;
  cancelled: boolean;
}

export interface FakeTimers extends Scheduler {
  advance(ms: number): void;
  waiting(): number;
}

interface FakeClock {
  at: number;
}

function timersOf(clock: FakeClock): FakeTimers {
  const scheduled: Scheduled[] = [];
  function nextDue(limit: number): Scheduled | undefined {
    return scheduled
      .filter((entry) => !entry.cancelled && entry.at <= limit)
      .sort((a, b) => a.at - b.at)[0];
  }
  return {
    after: (delayMs, run) => {
      const entry: Scheduled = { at: clock.at + delayMs, run, cancelled: false };
      scheduled.push(entry);
      return () => {
        entry.cancelled = true;
      };
    },
    advance: (ms) => {
      const limit = clock.at + ms;
      for (let due = nextDue(limit); due !== undefined; due = nextDue(limit)) {
        due.cancelled = true;
        clock.at = due.at;
        due.run();
      }
      clock.at = limit;
    },
    waiting: () => scheduled.filter((entry) => !entry.cancelled).length,
  };
}

export interface FakeEngine extends AudioEngine {
  readonly loaded: string[];
  readonly seeks: number[];
  readonly rates: number[];
  readonly volumes: number[];
  readonly pauses: number[];
  emit(event: EngineEvent): void;
}

export interface Harness {
  readonly player: Player;
  readonly engine: FakeEngine;
  readonly resolved: (readonly string[])[];
  readonly saved: QueueToSave[];
  readonly saving: { reply: Promise<void> };
  readonly telemetry: PlayStartPayload[];
  readonly warmedOrigins: string[];
  readonly cached: Set<string>;
  readonly filled: string[];
  readonly recovered: string[];
  readonly recovery: { fails: boolean };
  readonly audio: { version: string };
  readonly clock: { at: number };
  readonly wall: { skewMs: number };
  readonly timers: FakeTimers;
  readonly restore: { from: SavedQueue | null };
  readonly journeyEvents: ClientEvent[];
  readonly library: { tracks: QueueTrack[] };
  readonly opened: { journey: Journey<'app_opened'> | null };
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
  const rates: number[] = [];
  const volumes: number[] = [];
  const pauses: number[] = [];
  let position = 0;
  let sourced = false;
  return {
    loaded,
    seeks,
    rates,
    volumes,
    pauses,
    setRate: (rate) => {
      rates.push(rate);
    },
    setVolume: (volume) => {
      volumes.push(volume);
    },
    emit: (event) => {
      if (event.type === 'time') position = event.positionMs;
      for (const listener of [...listeners]) listener(event);
    },
    load: ({ url }) => {
      loaded.push(url);
      sourced = true;
    },
    play: () => Promise.resolve(),
    pause: () => {
      pauses.push(position);
    },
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
  const saving = { reply: Promise.resolve() };
  const telemetry: PlayStartPayload[] = [];
  const journeyEvents: ClientEvent[] = [];
  const opened: Harness['opened'] = { journey: null };
  const library: Harness['library'] = { tracks: [] };
  const recovered: string[] = [];
  const warmedOrigins: string[] = [];
  const cached = new Set<string>();
  const filled: string[] = [];
  const recovery = { fails: false };
  const audio = { version: 'v1' };
  const recoveryPort: AudioRecoveryPort = {
    recover: (trackId) => {
      recovered.push(trackId);
      return recovery.fails ? Promise.reject(new Error('recover refused')) : Promise.resolve();
    },
  };
  const clock = { at: START };
  const wall = { skewMs: 0 };
  const restore: Harness['restore'] = { from: null };
  const timers = timersOf(clock);
  const urls: AudioUrlsPort = {
    resolve: (ids) => {
      resolved.push(ids);
      const batch: AudioUrl[] = ids.map((trackId) => ({
        trackId,
        url: `https://audio.example/${trackId}.m4a`,
        expiresAt: clock.at + HOUR_MS,
        version: audio.version,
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
      return saving.reply;
    },
    libraryTracks: () => Promise.resolve({ tracks: library.tracks, truncated: false }),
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
    saving,
    telemetry,
    warmedOrigins,
    cached,
    filled,
    recovered,
    recovery,
    audio,
    clock,
    wall,
    timers,
    restore,
    player: createPlayer({
      scheduler: timers,
      engine,
      store,
      urls,
      recovery: recoveryPort,
      queueState,
      telemetry: sink,
      connection,
      clock: {
        now: () => clock.at + wall.skewMs,
        monotonicNow: () => clock.at,
        newSeed: () => SEED,
      },
      probes: { launchedAt: START, isSessionRenewing: () => false, isOnline: () => true },
      journeys: {
        env: {
          nowMs: () => clock.at,
          newCorrelationId: () => `journey-${String(journeyEvents.length + 1)}`,
        },
        record: (event) => journeyEvents.push(event),
        opened: () => {
          const { journey } = opened;
          return journey === null ? null : journey.fork();
        },
      },
    }),
    journeyEvents,
    opened,
    library,
  };
}
