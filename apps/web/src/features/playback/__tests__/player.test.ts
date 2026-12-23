import type { Harness } from '@features/playback/__tests__/playerHarness';
import { harnessOf, trackOf } from '@features/playback/__tests__/playerHarness';
import { deferred } from '@testing/fakeAuthSource';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const PROGRESS_STEP_MS = 1000;
const SETTLE_MS = 6000;
const ONE_DAY_MS = 86_400_000;
const SEEK_TARGET_MS = 42_000;
const REFETCH_AFTER_MS = 3_360_000;
const SOURCES_AFTER_RELOAD_AND_RETRY = 3;
const LAST_INDEX = 3;
const SOURCES_AFTER_ONE_RETRY = 2;
const FAST = 1.5;
const NOT_OFFERED = 9;
const QUIET = 0.4;
const TOO_LOUD = 7;
const TOO_QUIET = -1;
const QUEUE_SAVE_URL_REFRESH_AND_PLAY_START = 3;

async function settle(): Promise<void> {
  await vi.advanceTimersByTimeAsync(0);
}

async function startPlaying(harness: Harness): Promise<void> {
  await settle();
  harness.engine.emit({ type: 'playing' });
  harness.engine.emit({ type: 'time', positionMs: 0 });
  harness.clock.at += PROGRESS_STEP_MS;
  harness.engine.emit({ type: 'time', positionMs: PROGRESS_STEP_MS });
  await settle();
}

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('starting playback', () => {
  it('loads the presigned url of the chosen track and shows it loading, then playing', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a'), trackOf('b')], 0);
    expect(harness.player.getSnapshot()).toMatchObject({ phase: 'loading' });

    await settle();
    expect(harness.engine.loaded).toEqual(['https://audio.example/a.m4a']);
    harness.engine.emit({ type: 'playing' });

    expect(harness.player.getSnapshot()).toMatchObject({
      phase: 'playing',
      current: { key: 'a' },
    });
  });

  it('plays a cached track from the local copy with no url request, and reports cache_hit', async () => {
    const harness = harnessOf();
    harness.cached.add('a');
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);
    await vi.advanceTimersByTimeAsync(SETTLE_MS);

    expect(harness.engine.loaded).toEqual(['blob:a']);
    expect(harness.resolved).toEqual([]);
    expect(harness.telemetry[0]).toMatchObject({ cache_hit: true, url_prefetched: false });
  });

  it('uses a url fetched before the tap and reports url_prefetched', async () => {
    const harness = harnessOf();
    harness.player.warm(['a']);
    await settle();
    const requestsBeforeTap = harness.resolved.length;

    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);
    await vi.advanceTimersByTimeAsync(SETTLE_MS);

    expect(harness.resolved.slice(0, requestsBeforeTap)).toEqual([['a']]);
    expect(harness.telemetry[0]).toMatchObject({
      url_prefetched: true,
      cache_hit: false,
      outcome: 'playing',
      trigger: 'play',
    });
  });

  it('reports a cold start when nothing was ready in advance', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);
    await vi.advanceTimersByTimeAsync(SETTLE_MS);

    expect(harness.telemetry[0]).toMatchObject({
      url_prefetched: false,
      cache_hit: false,
      first_play_since_launch: true,
    });
  });

  it('measures start time on the monotonic clock, so a wall clock step changes nothing', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await settle();
    harness.wall.skewMs = -ONE_DAY_MS;
    harness.clock.at += PROGRESS_STEP_MS;
    harness.engine.emit({ type: 'playing' });
    harness.engine.emit({ type: 'time', positionMs: 0 });
    harness.clock.at += PROGRESS_STEP_MS;
    harness.engine.emit({ type: 'time', positionMs: PROGRESS_STEP_MS });
    await vi.advanceTimersByTimeAsync(SETTLE_MS);

    expect(harness.telemetry[0]).toMatchObject({ start_ms: PROGRESS_STEP_MS });
  });

  it('asks for the next track url once the first one is playing', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a'), trackOf('b')], 0);
    await startPlaying(harness);

    expect(harness.resolved.flat()).toContain('b');
  });
});

describe('moving through the queue', () => {
  it('skips forward and back, and the previous button restarts a track that has played a while', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a'), trackOf('b')], 0);
    await startPlaying(harness);

    harness.player.skipNext();
    await settle();
    expect(harness.player.getSnapshot().current?.key).toBe('b');

    harness.engine.emit({ type: 'time', positionMs: 10_000 });
    harness.player.skipPrevious();
    expect(harness.engine.seeks).toEqual([0]);
    expect(harness.player.getSnapshot().current?.key).toBe('b');

    harness.engine.emit({ type: 'time', positionMs: 0 });
    harness.player.skipPrevious();
    await settle();
    expect(harness.player.getSnapshot().current?.key).toBe('a');
  });

  it('moves on when a track ends and stops after the last one', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a'), trackOf('b')], 0);
    await startPlaying(harness);

    harness.engine.emit({ type: 'ended' });
    await settle();
    expect(harness.player.getSnapshot().current?.key).toBe('b');

    harness.engine.emit({ type: 'ended' });
    expect(harness.player.getSnapshot().phase).toBe('ended');
  });

  it('repeats the whole queue when repeat is on', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);
    harness.player.cycleRepeat();

    expect(harness.player.getSnapshot().repeat).toBe('all');
    harness.engine.emit({ type: 'ended' });
    await settle();
    expect(harness.player.getSnapshot()).toMatchObject({ current: { key: 'a' }, phase: 'loading' });
  });

  it('puts a track next, adds one last, reorders and removes', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a'), trackOf('b')], 0);
    await startPlaying(harness);

    harness.player.playNext([trackOf('c')]);
    harness.player.enqueue([trackOf('d')]);
    expect(harness.player.getSnapshot().queue.map((track) => track.key)).toEqual([
      'a',
      'c',
      'b',
      'd',
    ]);

    harness.player.moveEntry(LAST_INDEX, LAST_INDEX - 1);
    harness.player.removeEntry(1);
    expect(harness.player.getSnapshot().queue.map((track) => track.key)).toEqual(['a', 'd', 'b']);
  });

  it('keeps the given order when several tracks are put next into an empty queue', async () => {
    const harness = harnessOf();

    harness.player.playNext([trackOf('a'), trackOf('b'), trackOf('c')]);

    expect(harness.player.getSnapshot().queue.map((track) => track.key)).toEqual(['a', 'b', 'c']);
  });

  it('shuffles the rest and back to the natural order', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a'), trackOf('b'), trackOf('c'), trackOf('d')], 0);
    await startPlaying(harness);

    harness.player.toggleShuffle();
    expect(harness.player.getSnapshot().shuffled).toBe(true);
    expect(harness.player.getSnapshot().current?.key).toBe('a');

    harness.player.toggleShuffle();
    expect(harness.player.getSnapshot().queue.map((track) => track.key)).toEqual([
      'a',
      'b',
      'c',
      'd',
    ]);
  });
});

describe('when the audio version of the playing track changes', () => {
  it('loads the track again from the refetched url and keeps the position', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);
    harness.player.warm(['a']);
    expect(harness.engine.loaded).toHaveLength(1);

    harness.audio.version = 'v2';
    harness.clock.at += REFETCH_AFTER_MS;
    await vi.advanceTimersByTimeAsync(REFETCH_AFTER_MS);

    expect(harness.engine.loaded).toHaveLength(SOURCES_AFTER_ONE_RETRY);
    expect(harness.player.getSnapshot().current).toMatchObject({ key: 'a' });
  });

  it('keeps the one network retry of the source after a version reload', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);
    harness.player.warm(['a']);
    harness.audio.version = 'v2';
    harness.clock.at += REFETCH_AFTER_MS;
    await vi.advanceTimersByTimeAsync(REFETCH_AFTER_MS);
    expect(harness.engine.loaded).toHaveLength(SOURCES_AFTER_ONE_RETRY);
    harness.cached.clear();

    harness.engine.emit({ type: 'failed', reason: 'network' });
    await settle();

    expect(harness.engine.loaded).toHaveLength(SOURCES_AFTER_RELOAD_AND_RETRY);
  });

  it('does not reload for a track that is not the one playing', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a'), trackOf('b')], 0);
    await startPlaying(harness);
    harness.player.warm(['b']);
    await settle();

    harness.audio.version = 'v2';
    harness.clock.at += REFETCH_AFTER_MS;
    await vi.advanceTimersByTimeAsync(REFETCH_AFTER_MS);

    expect(harness.resolved.at(-1)).toEqual(['b']);
    expect(harness.engine.loaded).toHaveLength(1);
  });

  it('does not reload a source that plays from the local copy', async () => {
    const harness = harnessOf();
    harness.cached.add('a');
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);
    harness.player.warm(['a']);
    await settle();

    harness.audio.version = 'v2';
    harness.clock.at += REFETCH_AFTER_MS;
    await vi.advanceTimersByTimeAsync(REFETCH_AFTER_MS);

    expect(harness.resolved.at(-1)).toEqual(['a']);
    expect(harness.engine.loaded).toEqual(['blob:a']);
  });

  it('does not reload when a refetched url has the same version', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);
    harness.player.warm(['a']);

    harness.clock.at += REFETCH_AFTER_MS;
    await vi.advanceTimersByTimeAsync(REFETCH_AFTER_MS);

    expect(harness.engine.loaded).toHaveLength(1);
  });
});

describe('pausing and seeking', () => {
  it('pauses and resumes the same source without asking for a new url', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);

    harness.player.toggle();
    expect(harness.player.getSnapshot().phase).toBe('paused');
    const requests = harness.resolved.length;

    harness.player.toggle();
    expect(harness.player.getSnapshot().phase).toBe('loading');
    expect(harness.resolved).toHaveLength(requests);
  });

  it('seeks the engine and shows the new position', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);

    harness.player.seek(SEEK_TARGET_MS);

    expect(harness.engine.seeks).toEqual([SEEK_TARGET_MS]);
    expect(harness.player.getSnapshot().positionMs).toBe(SEEK_TARGET_MS);
  });
});

describe('when playing fails', () => {
  it('tries a fresh url once, then says the network failed and can be retried', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);
    harness.cached.clear();

    harness.engine.emit({ type: 'failed', reason: 'network' });
    await settle();
    expect(harness.engine.loaded).toHaveLength(SOURCES_AFTER_ONE_RETRY);

    harness.engine.emit({ type: 'failed', reason: 'network' });
    expect(harness.player.getSnapshot()).toMatchObject({ phase: 'failed', failure: 'offline' });

    harness.player.retry();
    await settle();
    expect(harness.player.getSnapshot()).toMatchObject({ phase: 'loading', failure: null });
  });

  it('calls a decode error unplayable without retrying', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);

    harness.engine.emit({ type: 'failed', reason: 'decode' });

    expect(harness.player.getSnapshot()).toMatchObject({ phase: 'failed', failure: 'unplayable' });
    expect(harness.engine.loaded).toHaveLength(1);
  });

  it('asks the server to recover a track whose audio cannot play, once, and still shows the failure', async () => {
    const harness = harnessOf();
    harness.recovery.fails = true;
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);

    harness.engine.emit({ type: 'failed', reason: 'decode' });
    harness.engine.emit({ type: 'failed', reason: 'decode' });
    await settle();

    expect(harness.recovered).toEqual(['a']);
    expect(harness.player.getSnapshot()).toMatchObject({ phase: 'failed', failure: 'unplayable' });
  });

  it('does not ask for recovery when the failure is only a first network drop', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);
    harness.cached.clear();

    harness.engine.emit({ type: 'failed', reason: 'network' });
    await settle();

    expect(harness.recovered).toEqual([]);
  });

  it('marks a track without audio as unplayable', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('x', { trackId: null })], 0);
    await settle();

    expect(harness.player.getSnapshot()).toMatchObject({ phase: 'failed', failure: 'unplayable' });
  });
});

describe('saving and restoring the queue', () => {
  it('saves the queue after playback starts', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a'), trackOf('b')], 1);
    await startPlaying(harness);
    harness.player.flush();
    await settle();

    expect(harness.saved.at(-1)).toMatchObject({ trackIds: ['a', 'b'], currentIndex: 1 });
  });

  it('saves the same queue again for the next account when the last save ends after sign out', async () => {
    const harness = harnessOf();
    const lateReply = deferred<void>();
    harness.saving.reply = lateReply.promise;
    harness.player.playTracks([trackOf('a')], 0);
    harness.player.flush();

    harness.player.reset();
    lateReply.resolve();
    await settle();
    expect(harness.saved).toMatchObject([{ trackIds: ['a'] }]);

    harness.player.playTracks([trackOf('a')], 0);
    harness.player.flush();
    await settle();

    expect(harness.saved).toMatchObject([{ trackIds: ['a'] }, { trackIds: ['a'] }]);
  });

  it('restores a saved queue paused at its position, without playing', async () => {
    const harness = harnessOf();
    harness.restore.from = {
      trackIds: ['a', 'b'],
      naturalOrder: ['a', 'b'],
      currentIndex: 1,
      positionMs: 30_000,
      shuffled: false,
      repeat: 'off',
      source: null,
      currentTrack: trackOf('b'),
      currentUnavailable: false,
    };
    harness.player.start();
    await settle();

    expect(harness.player.getSnapshot()).toMatchObject({
      phase: 'paused',
      current: { key: 'b' },
      positionMs: 30_000,
    });
    expect(harness.telemetry).toEqual([]);
  });

  async function restoredFromLibrary(unavailable: boolean): Promise<Harness> {
    const harness = harnessOf();
    harness.library.tracks = [trackOf('a'), trackOf('b')];
    harness.restore.from = {
      trackIds: ['a', 'b'],
      naturalOrder: ['a', 'b'],
      currentIndex: 0,
      positionMs: 0,
      shuffled: false,
      repeat: 'off',
      source: { kind: 'library' },
      currentTrack: null,
      currentUnavailable: unavailable,
    };
    harness.player.start();
    await settle();
    return harness;
  }

  it('shows the restored source and unavailable flag', async () => {
    const harness = await restoredFromLibrary(true);

    expect(harness.player.getSnapshot()).toMatchObject({
      playingFrom: { kind: 'library' },
      currentUnavailable: true,
    });
  });

  it('clears the unavailable flag when the restored song ends and another starts', async () => {
    const harness = await restoredFromLibrary(true);

    harness.engine.emit({ type: 'ended' });

    expect(harness.player.getSnapshot()).toMatchObject({
      current: { key: 'b' },
      currentUnavailable: false,
    });
  });

  it('clears the unavailable flag when the restored song starts playing', async () => {
    const harness = await restoredFromLibrary(true);

    harness.engine.emit({ type: 'playing' });

    expect(harness.player.getSnapshot()).toMatchObject({
      current: { key: 'a' },
      currentUnavailable: false,
    });
  });

  it('keeps the restored source through shuffle, repeat and skip, and saves it', async () => {
    const harness = await restoredFromLibrary(false);

    harness.player.toggleShuffle();
    harness.player.cycleRepeat();
    harness.player.skipNext();
    harness.player.flush();
    await settle();

    expect(harness.player.getSnapshot().playingFrom).toEqual({ kind: 'library' });
    expect(harness.saved.at(-1)).toMatchObject({ source: { kind: 'library' } });
  });

  it('sends the restored source with the first position save after a restore', async () => {
    const harness = await restoredFromLibrary(false);

    harness.engine.emit({ type: 'playing' });
    harness.player.pause();
    await settle();

    expect(harness.saved.at(-1)).toMatchObject({ source: { kind: 'library' } });
  });

  it('forgets the restored source when a new queue is played', async () => {
    const harness = await restoredFromLibrary(false);

    harness.player.playTracks([trackOf('b')], 0);
    harness.player.flush();
    await settle();

    expect(harness.player.getSnapshot().playingFrom).toBeNull();
    expect(harness.saved.at(-1)).toMatchObject({ source: null });
  });

  it('forgets the unavailable flag when a new queue plays the same song', async () => {
    const harness = await restoredFromLibrary(true);

    harness.player.playTracks([trackOf('a')], 0);

    expect(harness.player.getSnapshot()).toMatchObject({
      current: { key: 'a' },
      playingFrom: null,
      currentUnavailable: false,
    });
  });

  it('keeps the restored source when a song is added to the queue', async () => {
    const harness = await restoredFromLibrary(false);

    harness.player.enqueue([trackOf('c')]);

    expect(harness.player.getSnapshot().playingFrom).toEqual({ kind: 'library' });
  });

  it('forgets the queue and the local copies on sign out', async () => {
    const harness = harnessOf();
    harness.cached.add('a');
    harness.player.playTracks([trackOf('a')], 0);
    await startPlaying(harness);

    harness.player.reset();
    await settle();

    expect(harness.player.getSnapshot()).toMatchObject({ current: null, phase: 'idle', queue: [] });
    expect(harness.cached.size).toBe(0);
  });

  it.each([
    ['while a song loads', false],
    ['before a song has moved', true],
  ])('leaves no timer waiting after a sign out %s', async (_when, isAudible) => {
    const harness = harnessOf();
    harness.player.warm(['a']);
    harness.player.playTracks([trackOf('a')], 0);
    await settle();
    if (isAudible) harness.engine.emit({ type: 'playing' });
    expect(vi.getTimerCount()).toBe(QUEUE_SAVE_URL_REFRESH_AND_PLAY_START);

    harness.player.reset();

    expect(vi.getTimerCount()).toBe(0);
  });

  it('puts speed and volume back to normal and full for the next person', () => {
    const harness = harnessOf();
    harness.player.setRate(FAST);
    harness.player.setVolume(QUIET);

    harness.player.reset();

    expect(harness.player.getSnapshot()).toMatchObject({ rate: 1, volume: 1 });
    expect(harness.engine.rates.at(-1)).toBe(1);
    expect(harness.engine.volumes.at(-1)).toBe(1);
  });
});

describe('playback speed', () => {
  it('starts at normal speed and passes a chosen speed to the audio', () => {
    const harness = harnessOf();
    expect(harness.player.getSnapshot().rate).toBe(1);

    harness.player.setRate(FAST);

    expect(harness.player.getSnapshot().rate).toBe(FAST);
    expect(harness.engine.rates).toEqual([FAST]);
  });

  it('ignores a speed the player does not offer', () => {
    const harness = harnessOf();

    harness.player.setRate(NOT_OFFERED);
    harness.player.setRate(Number.NaN);

    expect(harness.player.getSnapshot().rate).toBe(1);
    expect(harness.engine.rates).toEqual([]);
  });
});

describe('volume', () => {
  it('passes the volume to the audio and keeps it between 0 and 1', () => {
    const harness = harnessOf();

    harness.player.setVolume(QUIET);
    harness.player.setVolume(TOO_LOUD);
    harness.player.setVolume(TOO_QUIET);
    harness.player.setVolume(Number.NaN);

    expect(harness.engine.volumes).toEqual([QUIET, 1, 0, 0]);
    expect(harness.player.getSnapshot().volume).toBe(0);
  });
});
