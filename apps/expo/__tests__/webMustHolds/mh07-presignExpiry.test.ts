import { createElement, type ReactNode } from 'react';
import { act, renderHook } from '@testing-library/react-native';

import { signInTestUser } from '@testing/signInTestUser';
import { testAppAuth, testLifecycle, testTelemetry, TestServices } from '@testing/test/services';
import { partialOf } from '@testing/typedDoubles';
import { asTrackId } from '@shared/catalog';
import {
  usePlayback,
  PlayerProvider,
  createNativeSession,
  createPlayerStores,
  createTrackPlayerPlayback,
} from '@features/playback';
import { createTestPlaybackHttp } from '@testing/test/api';
import { testPlayerQueue, testQueue } from '@testing/fakes/playback/testQueue';

import { libraryTrack } from '@features/playback/__tests__/fixtures';
import { WebPlaybackProvider } from '@features/playback/view/WebPlaybackProvider';

const stores = createPlayerStores(testTelemetry);
const port = createTestPlaybackHttp({ pinnedUri: () => undefined });
const session = createNativeSession({
  port,
  stores,
  lifecycle: testLifecycle,
  authSource: testAppAuth.source,
  artworkPlaceholderUri: () => '',
});
const navigation = {
  openPlayer: () => undefined,
  openLyrics: () => undefined,
  openQueue: () => undefined,
  close: () => undefined,
};

const { __http } = require('@testing/doubles/fetch.js');

const PRESIGN_ROUTE = 'POST /v1/audio-urls';

const PRESIGN_TTL_MS = 60 * 60 * 1000;
const TRACK_ID = asTrackId('trk-1');

class FakeAudio {
  currentSrc = '';
  private srcAttribute = '';
  currentTime = 0;
  duration = Number.NaN;
  playbackRate = 1;
  paused = true;
  ended = false;
  readyState = 4;
  error: { code: number; message: string } | null = null;
  private readonly listeners = new Map<string, Set<() => void>>();

  get src(): string {
    return this.srcAttribute;
  }

  set src(url: string) {
    this.srcAttribute = url;
    this.load();
  }

  addEventListener(type: string, listener: () => void): void {
    const forType = this.listeners.get(type) ?? new Set();
    forType.add(listener);
    this.listeners.set(type, forType);
  }

  removeEventListener(type: string, listener: () => void): void {
    this.listeners.get(type)?.delete(listener);
  }

  emit(type: string): void {
    for (const listener of this.listeners.get(type) ?? []) listener();
  }

  play(): Promise<void> {
    this.paused = false;
    this.ended = false;
    this.emit('play');
    this.emit('playing');
    return Promise.resolve();
  }

  pause(): void {
    if (this.paused) return;
    this.paused = true;
    this.emit('pause');
  }

  removeAttribute(name: string): void {
    if (name === 'src') this.srcAttribute = '';
  }

  load(): void {
    this.currentSrc = this.srcAttribute;
    this.error = null;
  }
}

function presignedUrl(attempt: number): string {
  return `https://bucket.example/trk-1.mp3?sig=${attempt}`;
}

function replyWithPresign(attempt: number): void {
  __http.replyOnce(PRESIGN_ROUTE, {
    status: 200,
    json: { urls: [{ track_id: TRACK_ID, url: presignedUrl(attempt), version: 'v1' }] },
  });
}

function renderWebPlayback(now: () => number) {
  const audio = new FakeAudio();
  const wrapper = ({ children }: { children: ReactNode }) =>
    createElement(
      TestServices,
      null,
      createElement(
        PlayerProvider,
        {
          port,
          native: createTrackPlayerPlayback(session, testQueue),
          navigation,
          stores,
          queue: testPlayerQueue,
        },
        createElement(
          WebPlaybackProvider,
          { createAudio: () => partialOf<HTMLAudioElement>(audio), now },
          children,
        ),
      ),
    );
  const rendered = renderHook(() => usePlayback(), { wrapper });
  return { audio, playback: () => rendered.result.current };
}

beforeEach(async () => {
  await signInTestUser();
  replyWithPresign(1);
});

describe('mh07: a paused track resumes after its presigned URL expires (un-skipped)', () => {
  it('re-presigns and resumes from the same position when play is pressed past the presign TTL', async () => {
    let clock = 0;
    const now = () => clock;
    const { audio, playback } = renderWebPlayback(now);

    await act(() =>
      playback().play(libraryTrack({ source: { kind: 'library', trackId: TRACK_ID } })),
    );
    act(() => playback().seekTo(45_000));
    act(() => playback().pause());

    replyWithPresign(2);
    clock += PRESIGN_TTL_MS;
    await act(async () => playback().resume());

    expect(__http.countFor(PRESIGN_ROUTE)).toBe(2);
    expect(audio.src).toBe(presignedUrl(2));
    expect(audio.currentTime).toBe(45);
    expect(playback()).toMatchObject({ status: 'playing', errorMessage: null });
  });
});
