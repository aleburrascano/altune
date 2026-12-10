import type {
  AudioEngine,
  EngineEvent,
  EngineFailure,
} from '@features/playback/ports/playbackPorts';

const MS_PER_SECOND = 1000;
const MEDIA_ERR_NETWORK = 2;
const MEDIA_ERR_DECODE = 3;
const MEDIA_ERR_SRC_NOT_SUPPORTED = 4;

const FAILURES: ReadonlyMap<number, EngineFailure> = new Map([
  [MEDIA_ERR_NETWORK, 'network'],
  [MEDIA_ERR_DECODE, 'decode'],
  [MEDIA_ERR_SRC_NOT_SUPPORTED, 'unsupported'],
]);

function failureOf(error: MediaError | null): EngineFailure {
  return FAILURES.get(error?.code ?? 0) ?? 'unknown';
}

function toMs(seconds: number): number {
  return Math.round(seconds * MS_PER_SECOND);
}

export function createHtmlAudioEngine(audio: HTMLAudioElement): AudioEngine {
  const listeners = new Set<(event: EngineEvent) => void>();
  audio.preload = 'auto';

  function emit(event: EngineEvent): void {
    for (const listener of [...listeners]) listener(event);
  }

  function onPause(): void {
    if (!audio.ended) emit({ type: 'paused' });
  }

  function onDuration(): void {
    if (Number.isFinite(audio.duration))
      emit({ type: 'duration', durationMs: toMs(audio.duration) });
  }

  const forwarded: readonly (readonly [string, () => void])[] = [
    ['playing', () => emit({ type: 'playing' })],
    ['waiting', () => emit({ type: 'waiting' })],
    ['pause', onPause],
    ['ended', () => emit({ type: 'ended' })],
    ['canplay', () => emit({ type: 'ready' })],
    ['timeupdate', () => emit({ type: 'time', positionMs: toMs(audio.currentTime) })],
    ['durationchange', onDuration],
    ['error', () => emit({ type: 'failed', reason: failureOf(audio.error) })],
  ];
  for (const [name, forward] of forwarded) audio.addEventListener(name, forward);

  return {
    setRate: (rate) => {
      audio.defaultPlaybackRate = rate;
      audio.playbackRate = rate;
    },
    setVolume: (volume) => {
      audio.volume = volume;
    },
    load: ({ url, startMs }) => {
      audio.src = url;
      if (startMs > 0) audio.currentTime = startMs / MS_PER_SECOND;
    },
    play: () => audio.play(),
    pause: () => {
      audio.pause();
    },
    seek: (positionMs) => {
      audio.currentTime = positionMs / MS_PER_SECOND;
    },
    release: () => {
      audio.pause();
      audio.removeAttribute('src');
      audio.load();
    },
    positionMs: () => toMs(audio.currentTime),
    hasSource: () => audio.hasAttribute('src'),
    listen: (listener) => {
      listeners.add(listener);
      return () => {
        listeners.delete(listener);
      };
    },
  };
}
