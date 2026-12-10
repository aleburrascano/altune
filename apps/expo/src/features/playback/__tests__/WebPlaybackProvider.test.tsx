import { testQueue as useQueueStore, useQueuePlayback } from '@testing/fakes/playback/testQueue';
import React from 'react';
import { act, renderHook } from '@testing-library/react-native';

import { type ResolvedAudioUrl, ApiError } from '@shared/apiClient';
import { asTrackId, type PlaybackTrack, type TrackId } from '@shared/catalog';
import { orderedQueueTracks } from '@features/playback/core/queueTypes';
import { usePlayback } from '@features/playback/view/usePlayback';
import { runSignOutCleanups } from '@testing/testServices';
import { appLoadedAt } from '@shared/timing';

import { signInTestUser } from '@testing/signInTestUser';

import type { PlaybackPort } from '@features/playback/ports/ports';
import {
  resetPlaybackHealth,
  flushPlaybackHealth,
  testStores,
  playerContext,
  createMemoryPlaybackPort,
} from '@features/playback/__tests__/fakes';
import { WebPlaybackProvider } from '@features/playback/view/WebPlaybackProvider';
import { resolveSource } from '@features/playback/core/webPresign';
import { toVolume } from '@features/playback/core/playbackVolume';
import { libraryTrack, previewTrack } from '@features/playback/__tests__/fixtures';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { flushPromises } from '@testing/flushPromises';
import { fakeOf, parseJson, setGlobal } from '@testing/typedDoubles';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';
const { __http } = require('@testing/doubles/fetch.js');

const HEALTH_ROUTE = EVENT_ROUTES;
const HTTP_ACCEPTED = 202;
const HTTP_SERVICE_UNAVAILABLE = 503;

const MEDIA_ERR_NETWORK = 2;
const MEDIA_ERR_DECODE = 3;
const MEDIA_ERR_SRC_NOT_SUPPORTED = 4;

const SECOND_ATTEMPT = 2;
const THIRD_ATTEMPT = 3;
const PRESIGN_CALLS_WITH_RETRY = 2;

const TWO_TRACKS = 2;
const THREE_TRACKS = 3;
const FIVE_TRACKS = 5;
const SIX_TRACKS = 6;
const FOURTH_TRACK_INDEX = 3;
const OUT_OF_RANGE_START = 5;
const THIRD_POSITION = 2;
const TTL_PERIODS = 2;
const MINUTES_PER_HOUR = 60;
const SEEK_ONE_SECOND_MS = 1000;

const MS_PER_SECOND = 1000;
const SECONDS_PER_MINUTE = 60;
const MINUTE_MS = SECONDS_PER_MINUTE * MS_PER_SECOND;
const SEEK_10S_MS = 10_000;
const SEEK_20S_MS = 20_000;
const SEEK_30S_MS = 30_000;
const SEEK_FRACTIONAL_MS = 42_500;
const SEEK_FRACTIONAL_SECONDS = 42.5;
const PLAYBACK_RATE = 1.5;
const RESUME_SECONDS = 12;
const OTHER_RESUME_SECONDS = 33;

interface WrapperProps {
  children: React.ReactNode;
}

interface RecordedRequest {
  path: string;
  body: string;
}

interface HealthPayload {
  payload: Record<string, number>;
}

const LEAKED_URL_PARTS = /deadbeef|X-Amz|cdn\.example/;

async function recordedFailures(): Promise<string[]> {
  flushPlaybackHealth();
  await act(async () => {
    await flushPromises();
  });
  const requests: RecordedRequest[] = __http.requests;
  return requests
    .filter((request) => isEventPath(request.path))
    .flatMap((request) => {
      const { payload } = parseJson<HealthPayload>(request.body);
      return Object.entries(payload)
        .filter(([key, n]) => key.startsWith('playback_failed_') && n > 0)
        .flatMap(([key, n]) => Array<string>(n).fill(key.slice('playback_failed_'.length)));
    });
}

function asAudioElement(audio: object): HTMLAudioElement {
  return fakeOf<HTMLAudioElement>(audio);
}

const presign = jest.fn<Promise<ResolvedAudioUrl[]>, [readonly TrackId[]]>();
const presigningPort: PlaybackPort = { ...createMemoryPlaybackPort(), fetchAudioUrls: presign };
const WithPlayer = playerContext(undefined, undefined, presigningPort);

const HAVE_ENOUGH_DATA = 4;

class FakeAudio {
  defaultPlaybackRate: number | undefined = undefined;
  currentSrc = '';
  private srcAttribute = '';
  currentTime = 0;
  duration = Number.NaN;
  playbackRate = 1;
  volume = 1;
  paused = true;
  ended = false;
  readyState = 0;
  error: { code: number; message: string } | null = null;
  playRejection: Error | null = null;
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

  listenerCount(): number {
    return [...this.listeners.values()].reduce((sum, forType) => sum + forType.size, 0);
  }

  emit(type: string): void {
    const registered = this.listeners.get(type);
    if (registered === undefined) return;
    for (const listener of registered) listener();
  }

  play(): Promise<void> {
    if (this.playRejection) return Promise.reject(this.playRejection);
    this.paused = false;
    this.ended = false;
    this.emit('play');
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
    this.readyState = 0;
    this.error = null;
  }

  bufferEnough(): void {
    this.readyState = HAVE_ENOUGH_DATA;
    this.emit('playing');
  }

  reachEnd(): void {
    this.paused = true;
    this.ended = true;
    this.emit('pause');
    this.emit('ended');
  }

  failWith(code: number, message = ''): void {
    this.error = { code, message };
    this.emit('error');
  }

  failWithoutDetail(): void {
    this.error = null;
    this.emit('error');
  }
}

function presignedUrl(id: string, attempt = 1): ResolvedAudioUrl {
  const trackId = asTrackId(id);
  return { trackId, url: `https://bucket.example/${trackId}.mp3?sig=${attempt}`, version: 'v1' };
}

interface Deferred<T> {
  promise: Promise<T>;
  resolve: (value: T) => void;
}

function deferred<T>(): Deferred<T> {
  function ignore(): void {
    return undefined;
  }
  let resolve: (value: T) => void = ignore;
  const promise = new Promise<T>((settle) => {
    resolve = settle;
  });
  return { promise, resolve };
}

function usePlaybackAndQueue() {
  const playback = usePlayback();
  return { playback, queue: useQueuePlayback(playback) };
}

function trackNamed(id: string): PlaybackTrack {
  return libraryTrack({ source: { kind: 'library', trackId: asTrackId(id) }, title: id });
}

function renderWebPlayback() {
  const audio = new FakeAudio();
  function wrapper({ children }: WrapperProps) {
    return (
      <WithPlayer>
        <WebPlaybackProvider createAudio={() => asAudioElement(audio)}>
          {children}
        </WebPlaybackProvider>
      </WithPlayer>
    );
  }
  const rendered = renderHook(() => usePlayback(), { wrapper });
  return { audio, rendered, playback: () => rendered.result.current };
}

async function playing(track: PlaybackTrack = libraryTrack()) {
  const view = renderWebPlayback();
  await act(() => view.playback().play(track));
  act(() => view.audio.bufferEnough());
  return view;
}

function renderWebPlaybackWithClock(now: () => number) {
  const audio = new FakeAudio();
  function wrapper({ children }: WrapperProps) {
    return (
      <WithPlayer>
        <WebPlaybackProvider createAudio={() => asAudioElement(audio)} now={now}>
          {children}
        </WebPlaybackProvider>
      </WithPlayer>
    );
  }
  const rendered = renderHook(() => usePlayback(), { wrapper });
  return { audio, playback: () => rendered.result.current };
}

const PRESIGN_TTL_MS = MINUTES_PER_HOUR * MINUTE_MS;

afterEach(() => {
  testStores().volume.setState({ volume: toVolume(1) });
});

beforeEach(async () => {
  await signInTestUser();
  __http.reset();
  __http.reply(HEALTH_ROUTE, { status: HTTP_ACCEPTED });
  resetPlaybackHealth();
  presign.mockReset();
  presign.mockImplementation(async (ids) => ids.map((id) => presignedUrl(id)));
  useQueueStore.getState().clearQueue();
  useQueueStore.getState().setRepeatMode('off');
});

describe('WebPlaybackProvider', () => {
  it('plays a library track from the presigned url of POST /v1/audio-urls', async () => {
    const { audio, playback } = await playing();

    expect(presign).toHaveBeenCalledWith(['trk-1']);
    expect(audio.src).toBe(presignedUrl('trk-1').url);
    expect(playback()).toMatchObject({ status: 'playing', track: { title: 'A Title' } });
  });

  it('reports loading while the presigned url is being fetched, then loading until audio buffers', async () => {
    const pending = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(pending.promise);
    const { audio, playback } = renderWebPlayback();

    act(() => void playback().play(libraryTrack()));
    const whilePresigning = playback().status;
    await act(async () => pending.resolve([presignedUrl('trk-1')]));

    expect(whilePresigning).toBe('loading');
    expect(audio.paused).toBe(false);
    expect(playback().status).toBe('loading');
  });

  it('plays a preview track from its preview url without presigning', async () => {
    const { audio, playback } = await playing(previewTrack());

    expect(presign).not.toHaveBeenCalled();
    expect(audio.src).toBe('https://cdn.example/p.mp3');
    expect(playback().status).toBe('playing');
  });

  it('pauses and resumes the loaded track', async () => {
    const { audio, playback } = await playing();

    act(() => playback().pause());
    const afterPause = playback().status;
    act(() => playback().resume());

    expect(afterPause).toBe('paused');
    expect(audio.paused).toBe(false);
    expect(playback().status).toBe('playing');
  });

  it('ignores resume when nothing is loaded', () => {
    const { audio, playback } = renderWebPlayback();

    act(() => playback().resume());

    expect(audio.paused).toBe(true);
    expect(playback().status).toBe('idle');
  });

  it('seeks the audio element and reports the position and duration it plays at', async () => {
    const { audio, playback } = await playing();

    act(() => playback().seekTo(SEEK_FRACTIONAL_MS));
    audio.duration = 180.25;
    act(() => {
      audio.emit('timeupdate');
      audio.emit('durationchange');
    });

    expect(audio.currentTime).toBe(SEEK_FRACTIONAL_SECONDS);
    expect(playback()).toMatchObject({ positionMs: 42_500, durationMs: 180_250 });
  });

  it('reports a zero duration while the stream length is unknown', async () => {
    const { audio, playback } = await playing();

    audio.duration = Number.POSITIVE_INFINITY;
    act(() => audio.emit('durationchange'));

    expect(playback().durationMs).toBe(0);
  });

  it('applies the volume chosen in the store to the audio element', async () => {
    const { audio, playback } = await playing();
    const CHOSEN_VOLUME = 0.3;

    act(() => testStores().volume.getState().setVolume(toVolume(CHOSEN_VOLUME)));
    expect(audio.volume).toBe(CHOSEN_VOLUME);
    expect(playback().status).toBe('playing');
  });

  it('sets the playback rate on the audio element', async () => {
    const { audio, playback } = await playing();

    act(() => playback().setRate(PLAYBACK_RATE));

    expect(audio.playbackRate).toBe(PLAYBACK_RATE);
  });

  it('reports loading while playback stalls for data', async () => {
    const { audio, playback } = await playing();

    audio.readyState = 2;
    act(() => audio.emit('waiting'));

    expect(playback().status).toBe('loading');
  });

  it('reports playing once enough data is buffered to play ahead', async () => {
    const { audio, playback } = renderWebPlayback();
    await act(() => playback().play(libraryTrack()));

    audio.readyState = 3;
    act(() => audio.emit('playing'));

    expect(playback().status).toBe('playing');
  });

  it('reports ended when only the ended event arrives', async () => {
    const { audio, playback } = await playing();

    audio.paused = true;
    audio.ended = true;
    act(() => audio.emit('ended'));

    expect(playback().status).toBe('ended');
  });

  it('reports paused after seeking back into a track that had ended', async () => {
    const { audio, playback } = await playing();
    act(() => audio.reachEnd());

    audio.ended = false;
    act(() => audio.emit('seeked'));

    expect(playback().status).toBe('paused');
  });

  it('reports ended when the track plays to its end', async () => {
    const { audio, playback } = await playing();

    act(() => audio.reachEnd());

    expect(playback().status).toBe('ended');
  });

  it('reports paused when the browser refuses to start playback', async () => {
    const view = renderWebPlayback();
    view.audio.playRejection = Object.assign(new Error('autoplay denied'), {
      name: 'NotAllowedError',
    });

    await act(() => view.playback().play(libraryTrack()));

    expect(view.playback().status).toBe('paused');
  });

  it.each([
    [MEDIA_ERR_NETWORK, 'network'],
    [MEDIA_ERR_DECODE, 'decode'],
    [MEDIA_ERR_SRC_NOT_SUPPORTED, 'unknown'],
  ] as const)('classifies media error code %i as %s', async (code, kind) => {
    const { audio, playback } = await playing();

    act(() => audio.failWith(code, 'MEDIA_ELEMENT_ERROR at https://bucket.example/x?sig=1'));

    expect(playback()).toMatchObject({ status: 'error', errorKind: kind });
    expect(playback().errorMessage).toContain('MEDIA_ELEMENT_ERROR');
    expect(playback().errorMessage).not.toContain('sig=1');
  });

  it('falls back to a readable message when the media error carries none', async () => {
    const { audio, playback } = await playing();

    act(() => audio.failWith(MEDIA_ERR_NETWORK));

    expect(playback().errorMessage).toBe('The audio could not be played');
  });

  it('reports an unknown error when the element fails without a media error', async () => {
    const { audio, playback } = await playing();

    act(() => audio.failWithoutDetail());

    expect(playback()).toMatchObject({
      status: 'error',
      errorKind: 'unknown',
      errorMessage: 'The audio could not be played',
    });
  });

  it('retries a failed track with a fresh presigned url and plays it', async () => {
    const { audio, playback } = await playing();
    act(() => audio.failWith(MEDIA_ERR_NETWORK));
    presign.mockResolvedValueOnce([presignedUrl('trk-1', SECOND_ATTEMPT)]);

    await act(async () => playback().retry());
    act(() => audio.bufferEnough());

    expect(presign).toHaveBeenCalledTimes(PRESIGN_CALLS_WITH_RETRY);
    expect(audio.src).toBe(presignedUrl('trk-1', SECOND_ATTEMPT).url);
    expect(playback()).toMatchObject({ status: 'playing', errorKind: null });
  });

  it('does nothing on retry when no track was played', () => {
    const { playback } = renderWebPlayback();

    act(() => playback().retry());

    expect(presign).not.toHaveBeenCalled();
    expect(playback().status).toBe('idle');
  });

  it('surfaces a failed presign as an error classified from its status', async () => {
    presign.mockRejectedValueOnce(new ApiError(HTTP_SERVICE_UNAVAILABLE, 'unavailable'));
    const { audio, playback } = renderWebPlayback();

    await act(() => playback().play(libraryTrack()));

    expect(audio.src).toBe('');
    expect(playback()).toMatchObject({ status: 'error', errorKind: 'network' });
  });

  it('surfaces a presign response without the track as not found', async () => {
    presign.mockResolvedValueOnce([presignedUrl('another-track')]);
    const { audio, playback } = renderWebPlayback();

    await act(() => playback().play(libraryTrack()));

    expect(audio.src).toBe('');
    expect(playback()).toMatchObject({
      status: 'error',
      errorKind: 'not_found',
      errorMessage: 'No audio is available for this track',
    });
  });

  it('ignores a media error from the previous source while the next one is presigning', async () => {
    const { audio, playback } = await playing();
    presign.mockReturnValueOnce(deferred<ResolvedAudioUrl[]>().promise);

    act(() => void playback().play(trackNamed('trk-2')));
    act(() => audio.failWith(MEDIA_ERR_NETWORK));

    expect(playback()).toMatchObject({ status: 'loading', errorKind: null });
  });

  it('stays loading when the released source reports playback events during the presign', async () => {
    const { audio, playback } = await playing();
    presign.mockReturnValueOnce(deferred<ResolvedAudioUrl[]>().promise);

    act(() => void playback().play(trackNamed('trk-2')));
    act(() => {
      audio.emit('pause');
      audio.emit('waiting');
    });

    expect(playback()).toMatchObject({ status: 'loading', track: { title: 'trk-2' } });
  });

  it('silences the previous track as soon as the next one starts presigning', async () => {
    const { audio, playback } = await playing();
    presign.mockReturnValueOnce(deferred<ResolvedAudioUrl[]>().promise);

    act(() => void playback().play(trackNamed('trk-2')));

    expect(audio.paused).toBe(true);
    expect(audio.currentSrc).toBe('');
  });

  it('ignores a presign started before a stop even after another track starts loading', async () => {
    const beforeStop = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(beforeStop.promise);
    presign.mockReturnValueOnce(deferred<ResolvedAudioUrl[]>().promise);
    const { audio, playback } = renderWebPlayback();

    act(() => void playback().play(trackNamed('trk-1')));
    act(() => playback().stop());
    act(() => void playback().play(trackNamed('trk-2')));
    await act(async () => beforeStop.resolve([presignedUrl('trk-1')]));

    expect(audio.src).toBe('');
    expect(playback()).toMatchObject({ status: 'loading', track: { title: 'trk-2' } });
  });

  it('keeps the latest track when an earlier presign resolves after it', async () => {
    const first = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(first.promise);
    const { audio, playback } = renderWebPlayback();

    act(() => void playback().play(trackNamed('trk-1')));
    await act(() => playback().play(trackNamed('trk-2')));
    await act(async () => first.resolve([presignedUrl('trk-1')]));

    expect(audio.src).toBe(presignedUrl('trk-2').url);
    expect(playback().track?.title).toBe('trk-2');
  });

  it('stops playback, releases the source and returns to idle', async () => {
    const { audio, playback } = await playing();

    act(() => playback().stop());

    expect(audio.paused).toBe(true);
    expect(audio.currentSrc).toBe('');
    expect(playback()).toMatchObject({ status: 'idle', track: null });
  });

  it('stops playback, releases the source and clears the queue on sign-out', async () => {
    const { audio, playback } = await playing();
    useQueueStore.getState().loadQueue([trackNamed('trk-1'), trackNamed('trk-2')], 0, null);

    act(() => runSignOutCleanups());

    expect(audio.currentSrc).toBe('');
    expect(audio.paused).toBe(true);
    expect(playback()).toMatchObject({ status: 'idle', track: null });
    expect(useQueueStore.getState().tracks).toHaveLength(0);
  });

  it('never plays a presign that resolves after sign-out', async () => {
    const pending = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(pending.promise);
    const { audio, playback } = renderWebPlayback();

    act(() => void playback().play(libraryTrack()));
    act(() => runSignOutCleanups());
    await act(async () => pending.resolve([presignedUrl('trk-1')]));

    expect(audio.src).toBe('');
    expect(playback()).toMatchObject({ status: 'idle', track: null });
  });

  it('releases the source and its listeners on unmount', async () => {
    const { audio, rendered } = await playing();

    rendered.unmount();

    expect(audio.currentSrc).toBe('');
    expect(audio.listenerCount()).toBe(0);
  });

  it('leaves the audio element alone on a sign-out after unmount', async () => {
    const { audio, rendered } = await playing();
    rendered.unmount();
    audio.src = 'https://elsewhere.example/audio.mp3';

    act(() => runSignOutCleanups());

    expect(audio.currentSrc).toBe('https://elsewhere.example/audio.mp3');
  });

  it('creates its own audio element when none is injected', async () => {
    const created: FakeAudio[] = [];
    setGlobal(
      'Audio',
      class extends FakeAudio {
        constructor() {
          super();
          created.push(this);
        }
      },
    );
    function wrapper({ children }: WrapperProps) {
      return (
        <WithPlayer>
          <WebPlaybackProvider>{children}</WebPlaybackProvider>
        </WithPlayer>
      );
    }
    const { result } = renderHook(() => usePlayback(), { wrapper });

    await act(() => result.current.play(libraryTrack()));
    Reflect.deleteProperty(globalThis, 'Audio');

    expect(created).toHaveLength(1);
    expect(created[0]?.src).toBe(presignedUrl('trk-1').url);
  });

  it('plays a single track outside any queue', async () => {
    useQueueStore.getState().loadQueue([trackNamed('trk-1'), trackNamed('trk-2')], 0, null);
    const { playback } = renderWebPlayback();

    await act(() => playback().play(trackNamed('trk-3')));

    expect(useQueueStore.getState().tracks).toHaveLength(0);
  });

  it('starts a queue at its start track', async () => {
    const queue = [trackNamed('trk-1'), trackNamed('trk-2')];
    const { audio, playback } = renderWebPlayback();

    await act(() => playback().startQueue(queue, 1));

    expect(presign).toHaveBeenCalledWith(['trk-2']);
    expect(audio.src).toBe(presignedUrl('trk-2').url);
    expect(playback().track?.title).toBe('trk-2');
  });

  it('starts a queue paused at the resume position when autoplay is off', async () => {
    const { audio, playback } = renderWebPlayback();

    await act(() =>
      playback().startQueue([trackNamed('trk-1')], 0, { autoplay: false, startPositionMs: 30_000 }),
    );

    expect(audio.currentTime).toBe(SEEK_30S_MS / MS_PER_SECOND);
    expect(audio.paused).toBe(true);
    expect(playback().status).toBe('paused');
  });

  it('ignores a start index outside the queue', async () => {
    const { playback } = renderWebPlayback();

    await act(() => playback().startQueue([trackNamed('trk-1')], OUT_OF_RANGE_START));

    expect(presign).not.toHaveBeenCalled();
    expect(playback().status).toBe('idle');
  });

  it('skips forward and back through the queue store', async () => {
    const queue = [trackNamed('trk-1'), trackNamed('trk-2')];
    useQueueStore.getState().loadQueue(queue, 0, null);
    const { audio, playback } = renderWebPlayback();

    await act(() => playback().skipNext());
    const afterNext = audio.src;
    await act(() => playback().skipPrevious());

    expect(afterNext).toBe(presignedUrl('trk-2').url);
    expect(audio.src).toBe(presignedUrl('trk-1').url);
  });

  it('plays the queue track the store moved to', async () => {
    useQueueStore.getState().loadQueue([trackNamed('trk-1'), trackNamed('trk-2')], 0, null);
    useQueueStore.getState().skipToIndex(1);
    const { audio, playback } = renderWebPlayback();

    await act(() => playback().skipToQueueIndex(1));

    expect(audio.src).toBe(presignedUrl('trk-2').url);
  });

  it('leaves the playing track alone on queue edits the store already holds', async () => {
    const { audio, playback } = await playing();
    const src = audio.src;

    await act(async () => {
      await expect(playback().appendToQueue(trackNamed('trk-2'))).resolves.toBeUndefined();
      await expect(playback().insertNext(trackNamed('trk-3'), 1)).resolves.toBeUndefined();
      await expect(playback().reorderUpcoming([])).resolves.toBeUndefined();
      await expect(playback().removeQueueIndex(1)).resolves.toBeUndefined();
    });

    expect(audio.src).toBe(src);
    expect(playback().status).toBe('playing');
  });

  it('restarts the current track instead of stepping back past the restart threshold', async () => {
    const { audio, playback } = await playing(trackNamed('trk-2'));
    audio.currentTime = 5;

    await act(() => playback().skipPrevious());

    expect(audio.src).toBe(presignedUrl('trk-2').url);
    expect(audio.currentTime).toBe(0);
  });

  it('steps to the previous queue track within the restart threshold', async () => {
    const queue = [trackNamed('trk-1'), trackNamed('trk-2')];
    useQueueStore.getState().loadQueue(queue, 1, null);
    const { audio, playback } = renderWebPlayback();
    await act(() => playback().startQueue(queue, 1));
    audio.currentTime = 1;

    await act(() => playback().skipPrevious());

    expect(audio.src).toBe(presignedUrl('trk-1').url);
  });

  it('advances to the next queue track when the current one ends', async () => {
    const queue = [trackNamed('trk-1'), trackNamed('trk-2')];
    useQueueStore.getState().loadQueue(queue, 0, null);
    const { audio, playback } = renderWebPlayback();
    await act(() => playback().startQueue(queue, 0));

    await act(async () => audio.reachEnd());

    expect(audio.src).toBe(presignedUrl('trk-2').url);
    expect(playback().track?.title).toBe('trk-2');
  });

  it('stays ended with no further track when the last one ends and repeat is off', async () => {
    const { audio, playback } = await playing(trackNamed('trk-2'));

    act(() => audio.reachEnd());

    expect(playback().status).toBe('ended');
    expect(audio.src).toBe(presignedUrl('trk-2').url);
  });

  it('wraps to the first queue track when the last one ends under repeat all', async () => {
    const queue = [trackNamed('trk-1'), trackNamed('trk-2')];
    useQueueStore.getState().loadQueue(queue, 1, null);
    useQueueStore.getState().setRepeatMode('all');
    const { audio, playback } = renderWebPlayback();
    await act(() => playback().startQueue(queue, 1));

    await act(async () => audio.reachEnd());

    expect(audio.src).toBe(presignedUrl('trk-1').url);
    expect(playback().track?.title).toBe('trk-1');
  });

  it('restarts the current track when it ends under repeat one', async () => {
    const queue = [trackNamed('trk-1')];
    useQueueStore.getState().loadQueue(queue, 0, null);
    useQueueStore.getState().setRepeatMode('one');
    const { audio, playback } = renderWebPlayback();
    await act(() => playback().startQueue(queue, 0));
    act(() => audio.bufferEnough());
    audio.currentTime = 120;

    act(() => audio.reachEnd());

    expect(audio.currentTime).toBe(0);
    expect(playback().status).toBe('playing');
    expect(presign).toHaveBeenCalledTimes(1);
  });

  it('re-presigns and resumes at the same position when seeking a stale presigned url', async () => {
    let clock = 0;
    function now(): number {
      return clock;
    }
    const { audio, playback } = renderWebPlaybackWithClock(now);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());

    presign.mockResolvedValueOnce([presignedUrl('trk-1', SECOND_ATTEMPT)]);
    clock += PRESIGN_TTL_MS;
    await act(async () => playback().seekTo(MINUTE_MS));

    expect(presign).toHaveBeenCalledTimes(PRESIGN_CALLS_WITH_RETRY);
    expect(audio.src).toBe(presignedUrl('trk-1', SECOND_ATTEMPT).url);
    expect(audio.currentTime).toBe(SECONDS_PER_MINUTE);
  });

  it('recovers from a network media error once the presigned url is stale', async () => {
    let clock = 0;
    function now(): number {
      return clock;
    }
    const { audio, playback } = renderWebPlaybackWithClock(now);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());
    audio.currentTime = RESUME_SECONDS;
    act(() => audio.pause());

    presign.mockResolvedValueOnce([presignedUrl('trk-1', SECOND_ATTEMPT)]);
    clock += PRESIGN_TTL_MS;
    await act(async () => audio.failWith(MEDIA_ERR_NETWORK));
    act(() => audio.bufferEnough());

    expect(presign).toHaveBeenCalledTimes(PRESIGN_CALLS_WITH_RETRY);
    expect(audio.src).toBe(presignedUrl('trk-1', SECOND_ATTEMPT).url);
    expect(audio.currentTime).toBe(RESUME_SECONDS);
    expect(playback()).toMatchObject({ status: 'playing', errorMessage: null });
  });

  it('ignores a network media error on a fresh presigned url', async () => {
    const { audio, playback } = await playing(trackNamed('trk-1'));

    act(() => audio.failWith(MEDIA_ERR_NETWORK));

    expect(presign).toHaveBeenCalledTimes(1);
    expect(playback()).toMatchObject({ status: 'error', errorKind: 'network' });
  });

  it('gives up with a retryable error when the re-presigned url errors again', async () => {
    let clock = 0;
    function now(): number {
      return clock;
    }
    const { audio, playback } = renderWebPlaybackWithClock(now);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());

    presign.mockResolvedValueOnce([presignedUrl('trk-1', SECOND_ATTEMPT)]);
    clock += PRESIGN_TTL_MS;
    await act(async () => audio.failWith(MEDIA_ERR_NETWORK));
    act(() => audio.failWith(MEDIA_ERR_NETWORK));

    expect(presign).toHaveBeenCalledTimes(PRESIGN_CALLS_WITH_RETRY);
    expect(playback()).toMatchObject({ status: 'error', errorKind: 'network' });
  });

  it('does not re-presign a seek while the initial presign is still pending', async () => {
    presign.mockReturnValueOnce(deferred<ResolvedAudioUrl[]>().promise);
    const { audio, playback } = renderWebPlayback();

    act(() => void playback().play(trackNamed('trk-1')));
    act(() => playback().seekTo(SEEK_ONE_SECOND_MS));

    expect(presign).toHaveBeenCalledTimes(1);
    expect(audio.src).toBe('');
  });

  it('treats a url right at the ttl margin as fresh, and just past it as stale', async () => {
    let clock = 0;
    function now(): number {
      return clock;
    }
    const { audio, playback } = renderWebPlaybackWithClock(now);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());

    clock += PRESIGN_TTL_MS - MINUTE_MS - 1;
    act(() => playback().seekTo(SEEK_10S_MS));

    expect(presign).toHaveBeenCalledTimes(1);

    clock += 1;
    presign.mockResolvedValueOnce([presignedUrl('trk-1', SECOND_ATTEMPT)]);
    await act(async () => playback().seekTo(SEEK_20S_MS));

    expect(presign).toHaveBeenCalledTimes(PRESIGN_CALLS_WITH_RETRY);
  });

  it('discards a stale-triggered re-presign that resolves after a newer track started', async () => {
    let clock = 0;
    function now(): number {
      return clock;
    }
    const { audio, playback } = renderWebPlaybackWithClock(now);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());

    const stalePresign = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(stalePresign.promise);
    clock += PRESIGN_TTL_MS;
    act(() => void playback().resume());
    await act(() => playback().play(trackNamed('trk-2')));
    await act(async () => stalePresign.resolve([presignedUrl('trk-1', SECOND_ATTEMPT)]));

    expect(audio.src).toBe(presignedUrl('trk-2').url);
    expect(playback().track?.title).toBe('trk-2');
  });

  it('reports loading while a stale-error recovery is in flight', async () => {
    let clock = 0;
    function now(): number {
      return clock;
    }
    const { audio, playback } = renderWebPlaybackWithClock(now);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());

    const stalePresign = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(stalePresign.promise);
    clock += PRESIGN_TTL_MS;
    act(() => void audio.failWith(MEDIA_ERR_NETWORK));

    expect(playback().status).toBe('loading');

    await act(async () => stalePresign.resolve([presignedUrl('trk-1', SECOND_ATTEMPT)]));
  });

  it('resumes recovery attempts for a newly loaded track after a previous track gave up', async () => {
    let clock = 0;
    function now(): number {
      return clock;
    }
    const { audio, playback } = renderWebPlaybackWithClock(now);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());

    presign.mockResolvedValueOnce([presignedUrl('trk-1', SECOND_ATTEMPT)]);
    clock += PRESIGN_TTL_MS;
    await act(async () => audio.failWith(MEDIA_ERR_NETWORK));
    act(() => audio.failWith(MEDIA_ERR_NETWORK));
    expect(playback()).toMatchObject({ status: 'error', errorKind: 'network' });

    await act(() => playback().play(trackNamed('trk-2')));
    act(() => audio.bufferEnough());
    presign.mockResolvedValueOnce([presignedUrl('trk-2', SECOND_ATTEMPT)]);
    clock += PRESIGN_TTL_MS;
    await act(async () => audio.failWith(MEDIA_ERR_NETWORK));
    act(() => audio.bufferEnough());

    expect(audio.src).toBe(presignedUrl('trk-2', SECOND_ATTEMPT).url);
    expect(playback()).toMatchObject({ status: 'playing', errorMessage: null });
  });

  it('re-presigns before restarting a repeat-one track whose presigned url has gone stale', async () => {
    let clock = 0;
    function now(): number {
      return clock;
    }
    const queue = [trackNamed('trk-1')];
    useQueueStore.getState().loadQueue(queue, 0, null);
    useQueueStore.getState().setRepeatMode('one');
    const { audio, playback } = renderWebPlaybackWithClock(now);
    await act(() => playback().startQueue(queue, 0));
    act(() => audio.bufferEnough());
    audio.currentTime = 90;

    presign.mockResolvedValueOnce([presignedUrl('trk-1', SECOND_ATTEMPT)]);
    clock += PRESIGN_TTL_MS;
    await act(async () => audio.reachEnd());
    act(() => audio.bufferEnough());

    expect(presign).toHaveBeenCalledTimes(PRESIGN_CALLS_WITH_RETRY);
    expect(audio.src).toBe(presignedUrl('trk-1', SECOND_ATTEMPT).url);
    expect(audio.currentTime).toBe(0);
    expect(playback().status).toBe('playing');
  });

  it('keeps a paused track paused after re-presigning a stale seek', async () => {
    let clock = 0;
    function now(): number {
      return clock;
    }
    const { audio, playback } = renderWebPlaybackWithClock(now);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());
    act(() => audio.pause());

    presign.mockResolvedValueOnce([presignedUrl('trk-1', SECOND_ATTEMPT)]);
    clock += PRESIGN_TTL_MS;
    await act(async () => playback().seekTo(SEEK_30S_MS));

    expect(audio.paused).toBe(true);
    expect(playback().status).toBe('paused');
  });
});

describe('WebPlaybackProvider through the queue controls a caller uses', () => {
  function renderWebQueue(now: () => number = Date.now) {
    const audio = new FakeAudio();
    function wrapper({ children }: WrapperProps) {
      return (
        <WithPlayer>
          <WebPlaybackProvider createAudio={() => asAudioElement(audio)} now={now}>
            {children}
          </WebPlaybackProvider>
        </WithPlayer>
      );
    }
    const rendered = renderHook(usePlaybackAndQueue, {
      wrapper,
    });
    return {
      audio,
      playback: () => rendered.result.current.playback,
      queue: () => rendered.result.current.queue,
    };
  }

  function album(count: number): PlaybackTrack[] {
    return Array.from({ length: count }, (_, i) => trackNamed(`trk-${String(i + 1)}`));
  }

  async function playEnd(audio: FakeAudio) {
    await act(async () => audio.reachEnd());
    act(() => audio.bufferEnough());
  }

  function presignedIds(): string[] {
    return presign.mock.calls.flatMap((call) => call[0]);
  }

  it('plays a playlist started from track 3 through 4 and 5 as each track ends', async () => {
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(FIVE_TRACKS), THIRD_POSITION, null));
    act(() => audio.bufferEnough());
    const first = playback().track?.title;

    await playEnd(audio);
    const second = playback().track?.title;
    await playEnd(audio);

    expect([first, second, playback().track?.title]).toEqual(['trk-3', 'trk-4', 'trk-5']);
    expect(audio.src).toBe(presignedUrl('trk-5').url);
    expect(playback()).toMatchObject({ status: 'playing', errorKind: null });
  });

  it('re-presigns the next track when its url went stale during a long pause', async () => {
    let clock = 0;
    presign.mockImplementation(async (ids) =>
      ids.map((id) => ({
        trackId: id,
        url: `https://bucket.example/${id}.mp3?at=${String(clock)}`,
        version: 'v1',
      })),
    );
    const { audio, playback, queue } = renderWebQueue(() => clock);
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    act(() => audio.bufferEnough());
    act(() => playback().pause());

    clock += TTL_PERIODS * PRESIGN_TTL_MS;
    await act(async () => playback().resume());
    act(() => audio.bufferEnough());
    await playEnd(audio);

    expect(audio.src).toBe('https://bucket.example/trk-2.mp3?at=7200000');
    expect(playback()).toMatchObject({ status: 'playing', track: { title: 'trk-2' } });
  });

  it('re-presigns and resumes when a stale url fails as an unsupported source', async () => {
    let clock = 0;
    const { audio, playback } = renderWebPlaybackWithClock(() => clock);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());
    audio.currentTime = OTHER_RESUME_SECONDS;

    presign.mockResolvedValueOnce([presignedUrl('trk-1', SECOND_ATTEMPT)]);
    clock += PRESIGN_TTL_MS;
    await act(async () => audio.failWith(MEDIA_ERR_SRC_NOT_SUPPORTED));
    act(() => audio.bufferEnough());

    expect(audio.src).toBe(presignedUrl('trk-1', SECOND_ATTEMPT).url);
    expect(audio.currentTime).toBe(OTHER_RESUME_SECONDS);
    expect(playback()).toMatchObject({ status: 'playing', errorMessage: null });
  });

  it('reports an error instead of staying loading when the re-presign request itself fails', async () => {
    let clock = 0;
    const { audio, playback } = renderWebPlaybackWithClock(() => clock);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());
    act(() => playback().pause());

    presign.mockRejectedValueOnce(new ApiError(HTTP_SERVICE_UNAVAILABLE, 'unavailable'));
    clock += PRESIGN_TTL_MS;
    await act(async () => playback().resume());

    expect(playback().status).toBe('error');
    expect(playback().errorMessage).not.toBeNull();
  });

  it('plays again on retry after giving up on a re-presigned url', async () => {
    let clock = 0;
    const { audio, playback } = renderWebPlaybackWithClock(() => clock);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());
    presign.mockResolvedValueOnce([presignedUrl('trk-1', SECOND_ATTEMPT)]);
    clock += PRESIGN_TTL_MS;
    await act(async () => audio.failWith(MEDIA_ERR_NETWORK));
    act(() => audio.failWith(MEDIA_ERR_NETWORK));

    presign.mockResolvedValueOnce([presignedUrl('trk-1', THIRD_ATTEMPT)]);
    await act(async () => playback().retry());
    act(() => audio.bufferEnough());

    expect(audio.src).toBe(presignedUrl('trk-1', THIRD_ATTEMPT).url);
    expect(playback()).toMatchObject({ status: 'playing', errorKind: null });
  });

  it('discards a next-track prefetch that resolves after stop', async () => {
    const late = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(Promise.resolve([presignedUrl('trk-1', 1)]));
    presign.mockReturnValueOnce(late.promise);
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    await act(async () => audio.bufferEnough());
    act(() => playback().stop());
    await act(async () => late.resolve([presignedUrl('trk-2', 1)]));
    presign.mockImplementation(async (ids) => ids.map((id) => presignedUrl(id, SECOND_ATTEMPT)));

    await act(() => playback().play(trackNamed('trk-2')));

    expect(audio.src).toBe(presignedUrl('trk-2', SECOND_ATTEMPT).url);
  });

  it('discards a next-track prefetch that resolves after sign-out', async () => {
    const late = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(Promise.resolve([presignedUrl('trk-1', 1)]));
    presign.mockReturnValueOnce(late.promise);
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    await act(async () => audio.bufferEnough());
    act(() => runSignOutCleanups());
    await act(async () => late.resolve([presignedUrl('trk-2', 1)]));
    presign.mockImplementation(async (ids) => ids.map((id) => presignedUrl(id, SECOND_ATTEMPT)));

    await act(() => playback().play(trackNamed('trk-2')));

    expect(audio.src).toBe(presignedUrl('trk-2', SECOND_ATTEMPT).url);
  });

  it('plays a prefetched next track from its cached presign when nothing intervenes', async () => {
    const { audio, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    await act(async () => audio.bufferEnough());
    presign.mockImplementation(async (ids) => ids.map((id) => presignedUrl(id, SECOND_ATTEMPT)));

    await playEnd(audio);

    expect(audio.src).toBe(presignedUrl('trk-2', 1).url);
  });

  it('plays the track after a removed next track when the current one ends', async () => {
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(THREE_TRACKS), 0, null));
    act(() => audio.bufferEnough());

    await act(async () => queue().removeFromQueue(1));
    await playEnd(audio);

    expect(playback().track?.title).toBe('trk-3');
    expect(audio.src).toBe(presignedUrl('trk-3').url);
  });

  it('plays the reordered next track when the current one ends', async () => {
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(THREE_TRACKS), 0, null));
    act(() => audio.bufferEnough());

    await act(async () => queue().moveQueueItem(THIRD_POSITION, 1));
    await playEnd(audio);

    expect(playback().track?.title).toBe('trk-3');
    expect(audio.src).toBe(presignedUrl('trk-3').url);
  });

  it('plays a track queued with play next when the current one ends', async () => {
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(THREE_TRACKS), 0, null));
    act(() => audio.bufferEnough());

    await act(async () => queue().playNext(trackNamed('trk-9')));
    await playEnd(audio);

    expect(playback().track?.title).toBe('trk-9');
    expect(audio.src).toBe(presignedUrl('trk-9').url);
  });

  it('plays a track added to the queue once the last queued track ends', async () => {
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(1), 0, null));
    act(() => audio.bufferEnough());

    await act(async () => queue().addToQueue(trackNamed('trk-9')));
    await playEnd(audio);

    expect(playback().track?.title).toBe('trk-9');
  });

  it('jumps to a queue track picked from the queue list', async () => {
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(FIVE_TRACKS), 0, null));
    act(() => audio.bufferEnough());

    await act(async () => queue().skipToIndex(FOURTH_TRACK_INDEX));

    expect(playback().track?.title).toBe('trk-4');
    expect(audio.src).toBe(presignedUrl('trk-4').url);
  });

  it('follows the shuffled order when the current track ends after shuffle is turned on', async () => {
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(SIX_TRACKS), 0, null));
    act(() => audio.bufferEnough());

    await act(async () => queue().toggleShuffle());
    const shuffledNext = orderedQueueTracks(useQueueStore.getState())[1]?.title;
    await playEnd(audio);

    expect(playback().track?.title).toBe(shuffledNext);
  });

  it('skips next through the queue controls to the following track', async () => {
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(THREE_TRACKS), 1, null));
    act(() => audio.bufferEnough());

    await act(async () => queue().skipToNext());

    expect(playback().track?.title).toBe('trk-3');
    expect(audio.src).toBe(presignedUrl('trk-3').url);
  });

  it('presigns the next queue track before the current one ends', async () => {
    const { audio, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(THREE_TRACKS), 0, null));
    act(() => audio.bufferEnough());
    expect(presignedIds()).toEqual(expect.arrayContaining(['trk-1', 'trk-2']));
  });

  it('keeps playing at 1.5x after the next track loads, though loading resets the element rate', async () => {
    const { audio, playback, queue } = renderWebQueue();
    const specLoad = audio.load.bind(audio);
    audio.load = () => {
      specLoad();
      audio.playbackRate = audio.defaultPlaybackRate ?? 1;
    };
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    act(() => audio.bufferEnough());
    act(() => playback().setRate(PLAYBACK_RATE));
    await playEnd(audio);
    expect(playback().track?.title).toBe('trk-2');
    expect(audio.playbackRate).toBe(PLAYBACK_RATE);
  });

  it('reuses an already-fresh prefetch on a repeated playing event instead of re-presigning', async () => {
    const { audio, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    act(() => audio.bufferEnough());
    await act(async () => undefined);
    act(() => audio.emit('playing'));
    expect(presignedIds().filter((id) => id === 'trk-2')).toHaveLength(1);
  });

  it('re-presigns a next track whose lone prefetch went stale before it is needed', async () => {
    let clock = 0;
    const { audio, queue } = renderWebQueue(() => clock);
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    act(() => audio.bufferEnough());
    clock += PRESIGN_TTL_MS;
    presign.mockResolvedValueOnce([presignedUrl('trk-2', SECOND_ATTEMPT)]);
    await playEnd(audio);
    expect(audio.src).toBe(presignedUrl('trk-2', SECOND_ATTEMPT).url);
  });

  it('presigns the track that becomes next after a queue edit the control layer never re-prefetched', async () => {
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(THREE_TRACKS), 0, null));
    act(() => audio.bufferEnough());
    useQueueStore.getState().reorderQueue(THIRD_POSITION, 1);
    await playEnd(audio);
    expect(playback().track?.title).toBe('trk-3');
    expect(audio.src).toBe(presignedUrl('trk-3').url);
  });

  it('advances to the prefetched next track without presigning it again', async () => {
    const { audio, playback, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    act(() => audio.bufferEnough());
    await act(async () => undefined);
    await playEnd(audio);
    expect(playback().track?.title).toBe('trk-2');
    expect(presign).toHaveBeenCalledTimes(PRESIGN_CALLS_WITH_RETRY);
  });

  it('re-prefetches immediately when a queue edit changes the next track', async () => {
    const { audio, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(THREE_TRACKS), 0, null));
    act(() => audio.bufferEnough());
    await act(async () => undefined);
    await act(async () => queue().moveQueueItem(THIRD_POSITION, 1));
    expect(presignedIds()).toEqual(expect.arrayContaining(['trk-1', 'trk-2', 'trk-3']));
  });

  it('does not cache a broken prefetch when the next track fails to presign ahead', async () => {
    const { audio, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    presign.mockRejectedValueOnce(new ApiError(HTTP_SERVICE_UNAVAILABLE, 'unavailable'));
    act(() => audio.bufferEnough());
    await act(async () => undefined);
    presign.mockResolvedValueOnce([presignedUrl('trk-2', SECOND_ATTEMPT)]);
    await playEnd(audio);
    expect(audio.src).toBe(presignedUrl('trk-2', SECOND_ATTEMPT).url);
  });
});

describe('WebPlaybackProvider queue re-presign fixes for PR #2923', () => {
  function renderWebQueue(now: () => number = Date.now) {
    const audio = new FakeAudio();
    function wrapper({ children }: WrapperProps) {
      return (
        <WithPlayer>
          <WebPlaybackProvider createAudio={() => asAudioElement(audio)} now={now}>
            {children}
          </WebPlaybackProvider>
        </WithPlayer>
      );
    }
    const rendered = renderHook(usePlaybackAndQueue, {
      wrapper,
    });
    return {
      audio,
      playback: () => rendered.result.current.playback,
      queue: () => rendered.result.current.queue,
    };
  }

  function album(count: number): PlaybackTrack[] {
    return Array.from({ length: count }, (_, i) => trackNamed(`trk-${String(i + 1)}`));
  }

  function presignedIds(): string[] {
    return presign.mock.calls.flatMap((call) => call[0]);
  }

  it('presigns the wrap-to-first track ahead under repeat all', async () => {
    const { audio, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(TWO_TRACKS), 1, null));
    useQueueStore.getState().setRepeatMode('all');
    act(() => audio.bufferEnough());

    expect(presignedIds()).toEqual(expect.arrayContaining(['trk-1', 'trk-2']));
  });

  it('discards a stale represign for a track after skipping away and back to it', async () => {
    let clock = 0;
    const { audio, playback, queue } = renderWebQueue(() => clock);
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    act(() => audio.bufferEnough());
    act(() => playback().pause());

    const stalePresign = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(stalePresign.promise);
    clock += PRESIGN_TTL_MS;
    act(() => void playback().resume());

    await act(async () => queue().skipToIndex(1));
    await act(async () => queue().skipToIndex(0));
    const srcAfterReturn = audio.src;

    await act(async () => stalePresign.resolve([presignedUrl('trk-1', SECOND_ATTEMPT)]));

    expect(audio.src).toBe(srcAfterReturn);
    expect(playback().track?.title).toBe('trk-1');
  });

  it('starts only one re-presign when two seeks land on a stale source before the first resolves', async () => {
    let clock = 0;
    function now(): number {
      return clock;
    }
    const { audio, playback } = renderWebPlaybackWithClock(now);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());

    const stalePresign = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(stalePresign.promise);
    clock += PRESIGN_TTL_MS;
    act(() => playback().seekTo(SEEK_10S_MS));
    act(() => playback().seekTo(SEEK_20S_MS));

    await act(async () => stalePresign.resolve([presignedUrl('trk-1', SECOND_ATTEMPT)]));

    expect(presign).toHaveBeenCalledTimes(PRESIGN_CALLS_WITH_RETRY);
  });
});

describe('WebPlaybackProvider repeat-one prefetch suppression for PR #2923', () => {
  function renderWebQueue(now: () => number = Date.now) {
    const audio = new FakeAudio();
    function wrapper({ children }: WrapperProps) {
      return (
        <WithPlayer>
          <WebPlaybackProvider createAudio={() => asAudioElement(audio)} now={now}>
            {children}
          </WebPlaybackProvider>
        </WithPlayer>
      );
    }
    const rendered = renderHook(usePlaybackAndQueue, {
      wrapper,
    });
    return {
      audio,
      playback: () => rendered.result.current.playback,
      queue: () => rendered.result.current.queue,
    };
  }

  function album(count: number): PlaybackTrack[] {
    return Array.from({ length: count }, (_, i) => trackNamed(`trk-${String(i + 1)}`));
  }

  function presignedIds(): string[] {
    return presign.mock.calls.flatMap((call) => call[0]);
  }

  it('does not prefetch the queue track after the current one while repeat one is set', async () => {
    const { audio, queue } = renderWebQueue();
    await act(async () => queue().playFromList(album(TWO_TRACKS), 0, null));
    useQueueStore.getState().setRepeatMode('one');
    act(() => audio.bufferEnough());

    expect(presignedIds()).not.toContain('trk-2');
  });
});

function renderWebQueueForHealth() {
  const audio = new FakeAudio();
  function wrapper({ children }: WrapperProps) {
    return (
      <WithPlayer>
        <WebPlaybackProvider createAudio={() => asAudioElement(audio)}>
          {children}
        </WebPlaybackProvider>
      </WithPlayer>
    );
  }
  const rendered = renderHook(() => useQueuePlayback(usePlayback()), { wrapper });
  return { audio, queue: () => rendered.result.current };
}

describe('WebPlaybackProvider failure health', () => {
  it('counts a surfaced media error once by its kind', async () => {
    const { audio } = await playing();

    act(() => audio.failWith(MEDIA_ERR_DECODE, 'decode broke'));

    expect(await recordedFailures()).toEqual(['decode']);
  });

  it('does not count the automatic re-presign retry, only the failure that finally surfaces', async () => {
    let clock = 0;
    const { audio, playback } = renderWebPlaybackWithClock(() => clock);
    await act(() => playback().play(trackNamed('trk-1')));
    act(() => audio.bufferEnough());

    clock += PRESIGN_TTL_MS;
    await act(async () => audio.failWith(MEDIA_ERR_NETWORK));
    expect(await recordedFailures()).toEqual([]);

    act(() => audio.failWith(MEDIA_ERR_NETWORK));
    expect(await recordedFailures()).toEqual(['network']);
  });

  it('counts a presign failure surfaced to the UI once', async () => {
    presign.mockRejectedValueOnce(new ApiError(HTTP_SERVICE_UNAVAILABLE, 'unavailable'));
    const view = renderWebPlayback();

    await act(() => view.playback().play(libraryTrack()));

    expect(view.playback().status).toBe('error');
    expect(await recordedFailures()).toHaveLength(1);
  });

  it('does not count a failed next-track prefetch nobody saw', async () => {
    const { audio, queue } = renderWebQueueForHealth();
    await act(async () =>
      queue().playFromList([trackNamed('trk-1'), trackNamed('trk-2')], 0, null),
    );
    presign.mockRejectedValue(new ApiError(HTTP_SERVICE_UNAVAILABLE, 'unavailable'));
    act(() => audio.bufferEnough());

    expect(await recordedFailures()).toEqual([]);
  });

  it('logs a redacted warning when play() is rejected and still syncs the phase', async () => {
    const recorded = recordLogs();
    const view = renderWebPlayback();
    view.audio.playRejection = new Error(
      'blocked https://cdn.example/a.mp3?X-Amz-Signature=deadbeef',
    );

    await act(() => view.playback().play(libraryTrack()));

    const logged = recorded.text();
    expect(logged).toContain('play() rejected');
    expect(logged).not.toMatch(LEAKED_URL_PARTS);
    expect(view.playback().status).toBe('paused');
  });
});

describe('WebPlaybackProvider play_start: tap to audio, step by step', () => {
  const URLS_MS = 120;
  const READY_MS = 300;
  const PLAYING_MS = 500;
  const GIVE_UP_MS = 60_000;
  const PROGRESS_MS = 80;
  const PROGRESS_WINDOW_MS = 5000;
  const AFTER_LAUNCH_MS = 3000;
  let clock = 0;

  function advancePosition(audio: FakeAudio): void {
    act(() => {
      audio.currentTime += 1;
      audio.emit('timeupdate');
    });
  }

  interface SentRequest {
    method: string;
    path: string;
    body?: string;
  }

  interface SentEvent {
    type?: string;
    payload: Record<string, unknown>;
  }

  async function sentPlayStarts(): Promise<Record<string, unknown>[]> {
    await act(async () => {
      await flushPromises();
    });
    const requests: SentRequest[] = __http.requests;
    return requests
      .filter((r) => r.method === 'POST' && isEventPath(r.path))
      .map((r) => parseJson<SentEvent>(r.body ?? '{}'))
      .filter((body) => body.type === 'play_start')
      .map((body) => body.payload);
  }

  function renderTimed() {
    clock = 0;
    const view = renderWebPlaybackWithClock(() => clock);
    return view;
  }

  beforeEach(() => {
    clock = 0;
  });

  it('times the audio-urls response, the first data and the audible start from the tap', async () => {
    const pending = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(pending.promise);
    const { audio, playback } = renderTimed();

    act(() => void playback().play(libraryTrack()));
    clock = URLS_MS;
    await act(async () => pending.resolve([presignedUrl('trk-1')]));
    clock = READY_MS;
    act(() => audio.emit('loadeddata'));
    clock = PLAYING_MS;
    act(() => audio.bufferEnough());
    clock = PLAYING_MS + PROGRESS_MS;
    advancePosition(audio);

    expect(await sentPlayStarts()).toEqual([
      expect.objectContaining({
        outcome: 'playing',
        trigger: 'play',
        cold: true,
        start_ms: PLAYING_MS,
        urls_ms: URLS_MS,
        ready_ms: READY_MS,
        progress_ms: PROGRESS_MS,
        prefetched: false,
        local: false,
        acquired: false,
        setup_needed: false,
        route: 'unknown',
        session_restoring: false,
      }),
    ]);
  });

  it('says how long after the app loaded the first tap came, and that later taps are not first', async () => {
    const { audio, playback } = renderTimed();
    clock = appLoadedAt() + AFTER_LAUNCH_MS;

    await act(() => playback().play(libraryTrack()));
    act(() => audio.bufferEnough());
    advancePosition(audio);
    await act(() => playback().play(libraryTrack()));
    act(() => audio.bufferEnough());
    advancePosition(audio);

    expect(await sentPlayStarts()).toEqual([
      expect.objectContaining({ first_play_since_launch: true, since_launch_ms: AFTER_LAUNCH_MS }),
      expect.objectContaining({ first_play_since_launch: false, since_launch_ms: AFTER_LAUNCH_MS }),
    ]);
  });

  it('sends without progress_ms when the position never advances inside the window', async () => {
    jest.useFakeTimers();
    const { audio, playback } = renderTimed();

    await act(() => playback().play(libraryTrack()));
    act(() => audio.bufferEnough());
    await act(async () => jest.advanceTimersByTimeAsync(PROGRESS_WINDOW_MS));
    const sent = await sentPlayStarts();
    jest.useRealTimers();

    expect(sent).toEqual([expect.objectContaining({ outcome: 'playing' })]);
    expect(sent[0]).not.toHaveProperty('progress_ms');
  });

  it('sends without progress_ms when the user pauses inside the window', async () => {
    const { audio, playback } = renderTimed();

    await act(() => playback().play(libraryTrack()));
    act(() => audio.bufferEnough());
    act(() => playback().pause());

    const sent = await sentPlayStarts();
    expect(sent).toEqual([expect.objectContaining({ outcome: 'playing' })]);
    expect(sent[0]).not.toHaveProperty('progress_ms');
  });

  it('sends only counts, flags and names: no track, user or url content', async () => {
    const { audio, playback } = renderTimed();

    await act(() => playback().play(libraryTrack()));
    act(() => audio.emit('canplay'));
    act(() => audio.bufferEnough());
    advancePosition(audio);

    const keys = (await sentPlayStarts()).map((payload) => Object.keys(payload).sort());
    expect(keys).toEqual([
      [
        'acquired',
        'cold',
        'first_play_since_launch',
        'local',
        'outcome',
        'prefetched',
        'progress_ms',
        'ready_ms',
        'route',
        'session_id',
        'session_restoring',
        'setup_needed',
        'since_launch_ms',
        'start_ms',
        'trigger',
        'urls_ms',
      ],
    ]);
  });

  it('leaves out the audio-urls step for a preview, which needs no presign', async () => {
    const { audio, playback } = renderTimed();

    await act(() => playback().play(previewTrack()));
    act(() => audio.bufferEnough());
    advancePosition(audio);

    const [sent] = await sentPlayStarts();
    expect(sent).toMatchObject({ outcome: 'playing', prefetched: false });
    expect(sent).not.toHaveProperty('urls_ms');
  });

  it('marks a skip onto a prefetched next track, with no audio-urls step, and later starts as warm', async () => {
    useQueueStore.getState().loadQueue([trackNamed('trk-1'), trackNamed('trk-2')], 0, null);
    const { audio, playback } = renderTimed();
    await act(() => playback().startQueue([trackNamed('trk-1'), trackNamed('trk-2')], 0));
    act(() => audio.bufferEnough());
    await act(async () => flushPromises());

    await act(() => playback().skipNext());
    act(() => audio.bufferEnough());
    advancePosition(audio);

    const sent = await sentPlayStarts();
    expect(sent[0]).toMatchObject({ prefetched: false, cold: true, trigger: 'queue' });
    expect(sent[1]).toMatchObject({ prefetched: true, cold: false, trigger: 'queue' });
    expect(sent[1]).not.toHaveProperty('urls_ms');
  });

  it('sends nothing for a track that advances on its own when the last one ends', async () => {
    useQueueStore.getState().loadQueue([trackNamed('trk-1'), trackNamed('trk-2')], 0, null);
    const { audio, playback } = renderTimed();
    await act(() => playback().startQueue([trackNamed('trk-1'), trackNamed('trk-2')], 0));
    act(() => audio.bufferEnough());
    await act(async () => flushPromises());

    await act(async () => audio.reachEnd());
    act(() => audio.bufferEnough());

    expect(await sentPlayStarts()).toHaveLength(1);
  });

  it('sends nothing for a load that does not autoplay', async () => {
    const { audio, playback } = renderTimed();

    await act(() => playback().startQueue([trackNamed('trk-1')], 0, { autoplay: false }));
    act(() => audio.bufferEnough());

    expect(await sentPlayStarts()).toEqual([]);
  });

  it('measures only the load that was not superseded', async () => {
    const first = deferred<ResolvedAudioUrl[]>();
    presign.mockReturnValueOnce(first.promise);
    const { audio, playback } = renderTimed();

    act(() => void playback().play(trackNamed('trk-1')));
    clock = URLS_MS;
    await act(() => playback().play(trackNamed('trk-2')));
    clock = READY_MS;
    await act(async () => first.resolve([presignedUrl('trk-1')]));
    clock = PLAYING_MS;
    act(() => audio.bufferEnough());
    advancePosition(audio);

    expect(await sentPlayStarts()).toEqual([
      expect.objectContaining({ start_ms: PLAYING_MS - URLS_MS }),
    ]);
  });

  it('sends nothing for a start abandoned by stop', async () => {
    jest.useFakeTimers();
    const { playback } = renderTimed();

    await act(() => playback().play(libraryTrack()));
    act(() => playback().stop());
    await act(async () => jest.advanceTimersByTimeAsync(GIVE_UP_MS));
    const sent = await sentPlayStarts();
    jest.useRealTimers();

    expect(sent).toEqual([]);
  });

  it('reports never_started when the audio never becomes audible', async () => {
    jest.useFakeTimers();
    const { playback } = renderTimed();

    await act(() => playback().play(libraryTrack()));
    clock = GIVE_UP_MS;
    await act(async () => jest.advanceTimersByTimeAsync(GIVE_UP_MS));
    const sent = await sentPlayStarts();
    jest.useRealTimers();

    expect(sent).toEqual([
      expect.objectContaining({ outcome: 'never_started', start_ms: GIVE_UP_MS }),
    ]);
  });
});

describe('resolveSource preview url trust', () => {
  it.each(['http://x/a.mp3', 'javascript:alert(1)', 'data:audio/mp3;base64,AAAA'])(
    'refuses %s',
    async (previewUrl) => {
      const outcome = await resolveSource(presigningPort, { kind: 'preview', previewUrl });
      expect(outcome).toHaveProperty('failure');
    },
  );

  it('still resolves an https preview url', async () => {
    expect(
      await resolveSource(presigningPort, {
        kind: 'preview',
        previewUrl: 'https://cdn.example/p.mp3',
      }),
    ).toEqual({
      url: 'https://cdn.example/p.mp3',
    });
  });
});
