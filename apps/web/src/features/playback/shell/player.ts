import { isUsable } from '@features/playback/core/audioUrls';
import type { PlayTrigger } from '@features/playback/core/playStart';
import type { QueueState, QueueStep } from '@features/playback/core/queue';
import {
  advance,
  currentKey,
  EMPTY_QUEUE,
  enqueue,
  jumpTo,
  keyAt,
  loadQueue,
  moveEntry,
  nextRepeat,
  playNext,
  removeEntry,
  shuffleQueue,
  skipNext,
  skipPrevious,
  unshuffleQueue,
} from '@features/playback/core/queue';
import { isRate, NORMAL_RATE } from '@features/playback/core/rate';
import { queueToSave, restoredQueue } from '@features/playback/core/savedQueue';
import type { QueueTrack } from '@features/playback/core/track';
import { FULL_VOLUME, toVolume } from '@features/playback/core/volume';
import type {
  AudioEngine,
  AudioRecoveryPort,
  AudioStore,
  AudioUrlsPort,
  CachedAudio,
  ConnectionWarmer,
  EngineEvent,
  EngineFailure,
  JourneyPort,
  PlayerClock,
  PlayerProbes,
  QueueStatePort,
  SavedSource,
  TelemetryPort,
} from '@features/playback/ports/playbackPorts';
import type {
  Player,
  PlayerPhase,
  PlayerSnapshot,
  PlayFailure,
} from '@features/playback/ports/player';
import { createFastStart } from '@features/playback/shell/fastStart';
import { createListenJourneys } from '@features/playback/shell/listenJourneys';
import { createPlayStartTracker } from '@features/playback/shell/playStartTracker';
import { createQueueSaver } from '@features/playback/shell/queueSaver';
import { createSleepTimer } from '@features/playback/shell/sleepTimer';
import { createUrlBook } from '@features/playback/shell/urlBook';
import { failureKindOf } from '@shared/failure';
import type { Scheduler } from '@shared/lifetime';
import { warn } from '@shared/log';
import { endQueueRestored } from '@shared/telemetry';

export interface PlayerDeps {
  readonly engine: AudioEngine;
  readonly store: AudioStore;
  readonly urls: AudioUrlsPort;
  readonly recovery: AudioRecoveryPort;
  readonly queueState: QueueStatePort;
  readonly telemetry: TelemetryPort;
  readonly connection: ConnectionWarmer;
  readonly clock: PlayerClock;
  readonly probes: PlayerProbes;
  readonly scheduler?: Scheduler | undefined;
  readonly journeys: JourneyPort;
}

interface LoadedSource {
  readonly trackId: string | null;
  readonly expiresAt: number | null;
  readonly version: string | null;
  readonly cached: CachedAudio | null;
  retried: boolean;
}

interface StartOptions {
  readonly trigger: PlayTrigger;
  readonly measure: boolean;
  readonly afterRetry?: true;
  readonly autoplay: boolean;
  readonly startMs: number;
}

type Resolution =
  | {
      readonly kind: 'ready';
      readonly url: string;
      readonly source: LoadedSource;
    }
  | { readonly kind: 'failed'; readonly failure: PlayFailure };

const RESTART_THRESHOLD_MS = 3000;
const POSITION_SAVE_INTERVAL_MS = 30_000;
const MS_PER_SECOND = 1000;
const MAX_WARMED_TRACKS = 10;

function entriesOf(tracks: readonly QueueTrack[]): Map<string, QueueTrack> {
  return new Map(tracks.map((track) => [track.key, track]));
}

function withTracks(
  entries: ReadonlyMap<string, QueueTrack>,
  tracks: readonly QueueTrack[],
): Map<string, QueueTrack> {
  return new Map([...entries, ...entriesOf(tracks)]);
}

function failureOfEngine(reason: EngineFailure): PlayFailure {
  return reason === 'network' ? 'offline' : 'unplayable';
}

export function createPlayer(deps: PlayerDeps): Player {
  const { engine, store, queueState, clock } = deps;
  const book = createUrlBook({
    urls: deps.urls,
    connection: deps.connection,
    now: clock.now,
    onVersionChange: (trackId, version) => {
      reloadOnNewVersion(trackId, version);
    },
  });
  const fastStart = createFastStart({ book, store });
  const tracker = createPlayStartTracker({
    telemetry: deps.telemetry,
    now: clock.monotonicNow,
    probes: deps.probes,
  });
  const listen = createListenJourneys({
    journeys: deps.journeys,
    now: clock.monotonicNow,
    isOnline: deps.probes.isOnline,
  });
  const listeners = new Set<() => void>();
  const recovered = new Set<string>();

  let queue: QueueState = EMPTY_QUEUE;
  let entries: ReadonlyMap<string, QueueTrack> = new Map();
  let ordered: readonly QueueTrack[] = [];
  let phase: PlayerPhase = 'idle';
  let positionMs = 0;
  let durationMs = 0;
  let failure: PlayFailure | null = null;
  let loadSeq = 0;
  let generation = 0;
  let source: LoadedSource | null = null;
  let bypassCacheFor: string | null = null;
  let restoring = false;
  let started = false;
  let lastPositionSaveAt = 0;
  let rate = NORMAL_RATE;
  let volume = FULL_VOLUME;
  let playingFrom: SavedSource | null = null;
  let unavailableKey: string | null = null;
  const sleep = createSleepTimer({
    now: clock.monotonicNow,
    scheduler: deps.scheduler,
    onChange: () => {
      publish();
    },
    onElapsed: () => {
      pauseNow();
    },
  });
  let snapshot: PlayerSnapshot = buildSnapshot();

  const saver = createQueueSaver({
    port: queueState,
    snapshot: () => (restoring ? null : queueToSave(queue, entries, positionMs, playingFrom)),
  });

  function buildSnapshot(): PlayerSnapshot {
    const key = currentKey(queue);
    return {
      current: key === null ? null : (entries.get(key) ?? null),
      phase,
      positionMs,
      durationMs,
      queue: ordered,
      currentIndex: queue.current,
      repeat: queue.repeat,
      shuffled: queue.shuffled,
      failure,
      rate,
      volume,
      sleepMinutesLeft: sleep.minutesLeft(),
      playingFrom,
      currentUnavailable: unavailableKey !== null && unavailableKey === key,
    };
  }

  function publish(): void {
    snapshot = buildSnapshot();
    for (const listener of [...listeners]) listener();
  }

  function setQueue(next: QueueState, nextEntries: ReadonlyMap<string, QueueTrack>): void {
    queue = next;
    entries = nextEntries;
    ordered = queue.order.map((key) => entries.get(key)).filter((track) => track !== undefined);
  }

  function currentTrack(): QueueTrack | null {
    const key = currentKey(queue);
    return key === null ? null : (entries.get(key) ?? null);
  }

  function nextTrack(): QueueTrack | null {
    if (queue.repeat === 'one') return null;
    const key =
      keyAt(queue, queue.current + 1) ?? (queue.repeat === 'all' ? keyAt(queue, 0) : null);
    return key === null ? null : (entries.get(key) ?? null);
  }

  function takeOver(): void {
    generation += 1;
    restoring = false;
  }

  function releaseSource(): void {
    source?.cached?.release();
    source = null;
  }

  function stopAudio(): void {
    loadSeq += 1;
    tracker.cancel();
    listen.leave('abandoned');
    listen.abandonRequest();
    engine.release();
    releaseSource();
    phase = 'idle';
    positionMs = 0;
    durationMs = 0;
    failure = null;
  }

  function isExpired(): boolean {
    const expiresAt = source?.expiresAt ?? null;
    return expiresAt !== null && !isUsable(expiresAt, clock.now());
  }

  async function resolve(track: QueueTrack, seq: number): Promise<Resolution> {
    if (track.previewUrl !== null) {
      return {
        kind: 'ready',
        url: track.previewUrl,
        source: { trackId: null, expiresAt: null, version: null, cached: null, retried: false },
      };
    }
    const trackId = track.trackId;
    if (trackId === null) return { kind: 'failed', failure: 'unplayable' };
    if (store.has(trackId) && bypassCacheFor !== trackId) {
      const cached = await store.open(trackId);
      if (cached !== null) {
        if (seq === loadSeq) tracker.noteCacheHit();
        return {
          kind: 'ready',
          url: cached.url,
          source: { trackId, expiresAt: null, version: null, cached, retried: false },
        };
      }
    }
    try {
      const taken = await book.take(trackId);
      if (seq === loadSeq) {
        if (taken.prefetched) tracker.noteUrlPrefetched();
        else tracker.noteUrlsResolved();
      }
      return {
        kind: 'ready',
        url: taken.url,
        source: {
          trackId,
          expiresAt: taken.expiresAt,
          version: taken.version,
          cached: null,
          retried: false,
        },
      };
    } catch (error) {
      warn('[playback] could not resolve audio for a track', error);
      return { kind: 'failed', failure: failureKindOf(error) };
    }
  }

  async function startCurrent(options: StartOptions): Promise<void> {
    const track = currentTrack();
    if (track === null) {
      stopAudio();
      publish();
      return;
    }
    loadSeq += 1;
    const seq = loadSeq;
    engine.release();
    releaseSource();
    phase = options.autoplay ? 'loading' : 'paused';
    positionMs = options.startMs;
    durationMs = (track.durationSeconds ?? 0) * MS_PER_SECOND;
    failure = null;
    if (options.measure) {
      listen.leave('abandoned');
      listen.request();
      tracker.begin(options.trigger);
    } else {
      tracker.cancel();
    }
    publish();
    const resolution = await resolve(track, seq);
    if (seq !== loadSeq) {
      if (resolution.kind === 'ready') resolution.source.cached?.release();
      return;
    }
    if (resolution.kind === 'failed') {
      tracker.cancel();
      listen.abandonRequest();
      phase = 'failed';
      failure = resolution.failure;
      publish();
      return;
    }
    source =
      options.afterRetry === true ? { ...resolution.source, retried: true } : resolution.source;
    engine.load({ url: resolution.url, startMs: options.startMs, autoplay: options.autoplay });
    if (options.autoplay) playEngine(seq);
  }

  function playEngine(seq: number): void {
    engine.play().catch((error: unknown) => {
      if (seq !== loadSeq) return;
      if (error instanceof Error && error.name === 'AbortError') return;
      tracker.cancel();
      listen.abandonRequest();
      if (error instanceof Error && error.name === 'NotAllowedError') {
        phase = 'paused';
      } else {
        phase = 'failed';
        failure = 'unplayable';
        warn('[playback] the browser refused to play', error);
      }
      publish();
    });
  }

  function prefetchAhead(): void {
    fastStart.afterPlaying(currentTrack(), nextTrack());
  }

  function startMeasured(trigger: PlayTrigger, startMs: number): void {
    void startCurrent({ trigger, measure: true, autoplay: true, startMs });
  }

  function isPlayingOrLoading(): boolean {
    return phase === 'playing' || phase === 'loading';
  }

  function onPlaying(): void {
    phase = 'playing';
    failure = null;
    unavailableKey = null;
    if (source !== null) source.retried = false;
    const prefetched = tracker.wasUrlPrefetched();
    tracker.notePlaying();
    listen.resumed();
    listen.audible({ nextWasPrefetched: prefetched });
    publish();
    prefetchAhead();
    saver.request();
  }

  function onPaused(): void {
    if (phase !== 'playing') return;
    phase = 'paused';
    tracker.noteNotPlaying();
    publish();
    saver.flush();
  }

  function onTime(time: number): void {
    positionMs = time;
    tracker.noteProgress(time);
    publish();
    if (
      phase === 'playing' &&
      clock.monotonicNow() - lastPositionSaveAt >= POSITION_SAVE_INTERVAL_MS
    ) {
      lastPositionSaveAt = clock.monotonicNow();
      saver.request();
    }
  }

  function onEnded(): void {
    const step = advance(queue);
    queue = step.state;
    if (step.play === null) listen.leave('completed');
    else listen.trackEnded();
    if (step.play === null) {
      phase = 'ended';
      publish();
      saver.flush();
      return;
    }
    if (queue.repeat === 'one' && source !== null && !isExpired()) {
      engine.seek(0);
      playEngine(loadSeq);
      return;
    }
    startMeasured('queue', 0);
    saver.request();
  }

  function onFailed(reason: EngineFailure): void {
    const loaded = source;
    if (loaded?.cached !== null && loaded?.cached !== undefined && loaded.trackId !== null) {
      bypassCacheFor = loaded.trackId;
      resumeWithFreshSource(loaded);
      return;
    }
    if (loaded !== null && !loaded.retried && reason !== 'decode') {
      resumeWithFreshSource(loaded);
      return;
    }
    tracker.cancel();
    listen.leave('failed');
    listen.abandonRequest();
    phase = 'failed';
    failure = failureOfEngine(reason);
    if (loaded?.trackId !== null && loaded?.trackId !== undefined) recoverOnce(loaded.trackId);
    publish();
  }

  function recoverOnce(trackId: string): void {
    if (recovered.has(trackId)) return;
    recovered.add(trackId);
    deps.recovery.recover(trackId).catch((error: unknown) => {
      warn('[playback] could not ask the server to recover a track', error);
    });
  }

  function resumeWithFreshSource(loaded: LoadedSource): void {
    if (loaded.trackId !== null) book.forget(loaded.trackId);
    void startCurrent({ ...resumeOptions(), afterRetry: true });
  }

  function reloadOnNewVersion(trackId: string, version: string): void {
    if (source?.trackId !== trackId || source.version === null || source.version === version) {
      return;
    }
    void startCurrent(resumeOptions());
  }

  function resumeOptions(): StartOptions {
    return {
      trigger: 'resume',
      measure: false,
      autoplay: isPlayingOrLoading(),
      startMs: engine.positionMs(),
    };
  }

  function onEngine(event: EngineEvent): void {
    switch (event.type) {
      case 'playing':
        onPlaying();
        return;
      case 'waiting':
        if (phase === 'playing') {
          phase = 'loading';
          listen.stalled();
          publish();
        }
        return;
      case 'paused':
        onPaused();
        return;
      case 'ended':
        onEnded();
        return;
      case 'ready':
        tracker.noteReady();
        return;
      case 'time':
        onTime(event.positionMs);
        return;
      case 'duration':
        durationMs = event.durationMs;
        publish();
        return;
      case 'failed':
        onFailed(event.reason);
        return;
    }
  }

  engine.listen(onEngine);

  function addAndStart(
    tracks: readonly QueueTrack[],
    apply: (state: QueueState, key: string) => QueueState,
  ): void {
    if (tracks.length === 0) return;
    takeOver();
    const wasEmpty = queue.order.length === 0;
    if (wasEmpty) playingFrom = null;
    let next = queue;
    for (const track of tracks) next = apply(next, track.key);
    setQueue(next, withTracks(entries, tracks));
    publish();
    saver.request();
    if (wasEmpty) startMeasured('play', 0);
    else if (phase === 'playing') prefetchAhead();
  }

  function stepTo(step: QueueStep, trigger: PlayTrigger): void {
    if (step.play === null) return;
    takeOver();
    queue = step.state;
    startMeasured(trigger, 0);
    saver.request();
  }

  async function restore(owned: number): Promise<void> {
    restoring = true;
    store.ready().catch((error: unknown) => {
      warn('[playback] the local audio cache is unavailable', error);
    });
    const opened = deps.journeys.opened();
    try {
      const fetchStart = clock.monotonicNow();
      const saved = await queueState.load();
      const fetchMs = Math.round(clock.monotonicNow() - fetchStart);
      if (saved === null || saved.trackIds.length === 0 || generation !== owned) return;
      const placeholder = saved.currentTrack;
      if (placeholder !== null) {
        setQueue(loadQueue(queue, [placeholder.key], 0), entriesOf([placeholder]));
        await startCurrent({
          trigger: 'resume',
          measure: false,
          autoplay: false,
          startMs: saved.positionMs,
        });
      }
      const loadStart = clock.monotonicNow();
      const library = await queueState.libraryTracks();
      const loadMs = Math.round(clock.monotonicNow() - loadStart);
      if (generation !== owned) return;
      const available = new Set(library.tracks.map((track) => track.key));
      const restored = restoredQueue(saved, available);
      if (restored === null) return;
      const sameCurrent = currentKey(restored.state) === currentKey(queue);
      setQueue(restored.state, entriesOf(library.tracks));
      playingFrom = saved.source;
      unavailableKey = saved.currentUnavailable ? currentKey(restored.state) : null;
      publish();
      if (!sameCurrent) {
        await startCurrent({
          trigger: 'resume',
          measure: false,
          autoplay: false,
          startMs: restored.positionMs,
        });
      }
      const done =
        opened === null
          ? undefined
          : endQueueRestored(opened, {
              same_track: sameCurrent,
              position_ms: restored.positionMs,
              fetch_saved_queue_ms: fetchMs,
              load_tracks_ms: loadMs,
            });
      if (done !== undefined) deps.journeys.record(done);
    } catch (error) {
      warn('[playback] could not restore the saved queue', error);
    } finally {
      if (generation === owned) restoring = false;
    }
  }

  return {
    getSnapshot: () => snapshot,
    subscribe: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
    playTracks: (tracks, startIndex) => {
      if (tracks.length === 0) return;
      takeOver();
      playingFrom = null;
      unavailableKey = null;
      setQueue(
        loadQueue(
          queue,
          tracks.map((track) => track.key),
          startIndex,
        ),
        entriesOf(tracks),
      );
      saver.request();
      startMeasured('play', 0);
    },
    playNext: (tracks) => {
      if (queue.order.length === 0) addAndStart(tracks, enqueue);
      else addAndStart([...tracks].reverse(), playNext);
    },
    enqueue: (tracks) => {
      addAndStart(tracks, enqueue);
    },
    toggle: () => {
      if (phase === 'ended') startMeasured('play', 0);
      else if (isPlayingOrLoading()) pauseNow();
      else resumeNow('resume');
    },
    pause: pauseNow,
    resume: (trigger = 'resume') => {
      resumeNow(trigger);
    },
    seek: (target) => {
      if (currentTrack() === null) return;
      if (isExpired()) {
        void startCurrent({
          trigger: 'resume',
          measure: false,
          autoplay: isPlayingOrLoading(),
          startMs: target,
        });
        return;
      }
      engine.seek(target);
      positionMs = target;
      publish();
    },
    skipNext: (trigger = 'queue') => {
      stepTo(skipNext(queue), trigger);
    },
    skipPrevious: (trigger = 'queue') => {
      if (positionMs > RESTART_THRESHOLD_MS) {
        engine.seek(0);
        positionMs = 0;
        publish();
        return;
      }
      stepTo(skipPrevious(queue), trigger);
    },
    jumpTo: (index) => {
      stepTo(jumpTo(queue, index), 'queue');
    },
    moveEntry: (from, to) => {
      takeOver();
      setQueue(moveEntry(queue, from, to), entries);
      publish();
      saver.request();
      if (phase === 'playing') prefetchAhead();
    },
    removeEntry: (index) => {
      const wasCurrent = index === queue.current;
      const next = removeEntry(queue, index);
      if (next === queue) return;
      takeOver();
      setQueue(next, entries);
      saver.request();
      if (!wasCurrent) {
        publish();
        if (phase === 'playing') prefetchAhead();
      } else if (next.order.length === 0) {
        playingFrom = null;
        stopAudio();
        publish();
      } else {
        void startCurrent({
          trigger: 'queue',
          measure: isPlayingOrLoading(),
          autoplay: isPlayingOrLoading(),
          startMs: 0,
        });
      }
    },
    toggleShuffle: () => {
      takeOver();
      setQueue(
        queue.shuffled ? unshuffleQueue(queue) : shuffleQueue(queue, clock.newSeed()),
        entries,
      );
      publish();
      saver.request();
      if (phase === 'playing') prefetchAhead();
    },
    cycleRepeat: () => {
      takeOver();
      setQueue({ ...queue, repeat: nextRepeat(queue.repeat) }, entries);
      publish();
      saver.request();
    },
    retry: () => {
      if (currentTrack() !== null) startMeasured('play', positionMs);
    },
    setRate: (next) => {
      if (!isRate(next)) return;
      rate = next;
      engine.setRate(rate);
      publish();
    },
    setVolume: (next) => {
      volume = toVolume(next);
      engine.setVolume(volume);
      publish();
    },
    startSleep: (minutes) => {
      sleep.start(minutes);
    },
    cancelSleep: () => {
      sleep.cancel();
    },
    warm: (trackIds) => {
      book.warm(trackIds.slice(0, MAX_WARMED_TRACKS));
    },
    start: () => {
      if (started) return;
      started = true;
      void restore(generation);
    },
    flush: () => {
      saver.flush();
    },
    reset: () => {
      takeOver();
      playingFrom = null;
      unavailableKey = null;
      started = false;
      sleep.cancel();
      rate = NORMAL_RATE;
      volume = FULL_VOLUME;
      engine.setRate(rate);
      engine.setVolume(volume);
      fastStart.cancel();
      saver.dispose();
      tracker.reset();
      recovered.clear();
      stopAudio();
      setQueue(EMPTY_QUEUE, new Map());
      book.clear();
      store.clear().catch((error: unknown) => {
        warn('[playback] could not clear the local audio cache', error);
      });
      publish();
    },
  };

  function pauseNow(): void {
    engine.pause();
    if (phase === 'playing' || phase === 'loading') {
      phase = 'paused';
      tracker.cancel();
      listen.abandonRequest();
      publish();
    }
    saver.flush();
  }

  function resumeNow(trigger: PlayTrigger): void {
    if (currentTrack() === null) return;
    if (engine.hasSource() && !isExpired() && failure === null) {
      tracker.begin(trigger);
      if (!listen.isListening()) listen.request();
      phase = 'loading';
      publish();
      playEngine(loadSeq);
      return;
    }
    startMeasured(trigger, positionMs);
  }
}
