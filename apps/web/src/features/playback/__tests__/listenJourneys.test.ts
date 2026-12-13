import type { Harness } from '@features/playback/__tests__/playerHarness';
import { harnessOf, trackOf } from '@features/playback/__tests__/playerHarness';
import { Journey } from '@shared/telemetry';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const TO_AUDIBLE_MS = 400;
const STALL_MS = 700;
const LISTEN_MS = 5000;
const OPEN_TO_RESTORE_MS = 900;
const FIRST = 0;
const SECOND = 1;
const THIRD = 2;
const FOURTH = 3;
const SAVED_POSITION_MS = 30_000;

async function settle(): Promise<void> {
  await vi.advanceTimersByTimeAsync(0);
}

function types(harness: Harness): string[] {
  return harness.journeyEvents.map((event) => event.type);
}

function correlation(harness: Harness, type: string): string | undefined {
  return harness.journeyEvents.find((event) => event.type === type)?.correlation_id;
}

async function listenTo(harness: Harness, id: string): Promise<void> {
  harness.player.playTracks([trackOf(id), trackOf('next')], 0);
  await settle();
  harness.clock.at += TO_AUDIBLE_MS;
  harness.engine.emit({ type: 'playing' });
}

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('the playback journeys', () => {
  it('sends play_requested at the request and audio_audible under the same id with the time between', async () => {
    const harness = harnessOf();
    await listenTo(harness, 'a');

    expect(types(harness)).toEqual(['play_requested', 'audio_audible']);
    const [requested, audible] = harness.journeyEvents;
    expect(requested?.payload).toMatchObject({ online: true, saved_offline: false });
    expect(audible?.correlation_id).toBe(requested?.correlation_id);
    expect(audible?.payload).toMatchObject({
      elapsed_ms: TO_AUDIBLE_MS,
      next_was_prefetched: false,
    });
  });

  it('sends audio_audible once, however often the engine says playing', async () => {
    const harness = harnessOf();
    await listenTo(harness, 'a');
    harness.engine.emit({ type: 'playing' });
    expect(types(harness).filter((type) => type === 'audio_audible')).toHaveLength(SECOND);
  });

  it('ends track_left, not completed, under the audible id when the person starts another track', async () => {
    const harness = harnessOf();
    await listenTo(harness, 'a');
    harness.clock.at += LISTEN_MS;
    harness.player.playTracks([trackOf('b')], 0);
    await settle();

    expect(types(harness)).toEqual([
      'play_requested',
      'audio_audible',
      'track_left',
      'play_requested',
    ]);
    const left = harness.journeyEvents[THIRD];
    expect(left?.correlation_id).toBe(correlation(harness, 'audio_audible'));
    expect(left?.payload).toMatchObject({
      completed: false,
      no_error: true,
      stall_ms: FIRST,
      elapsed_ms: LISTEN_MS,
    });
  });

  it('starts the next track from track_ended: it ends track_left as completed and audio_audible follows its id', async () => {
    const harness = harnessOf();
    await listenTo(harness, 'a');
    harness.engine.emit({ type: 'ended' });
    await settle();
    harness.clock.at += TO_AUDIBLE_MS;
    harness.engine.emit({ type: 'playing' });

    expect(types(harness)).toEqual([
      'play_requested',
      'audio_audible',
      'track_left',
      'track_ended',
      'audio_audible',
    ]);
    expect(harness.journeyEvents[SECOND + SECOND]?.payload).toMatchObject({ completed: true });
    expect(harness.journeyEvents[FOURTH]?.correlation_id).toBe(correlation(harness, 'track_ended'));
  });

  it('counts the time spent stalled in track_left', async () => {
    const harness = harnessOf();
    await listenTo(harness, 'a');
    harness.engine.emit({ type: 'waiting' });
    harness.clock.at += STALL_MS;
    harness.engine.emit({ type: 'playing' });
    harness.player.playTracks([trackOf('b')], 0);
    await settle();

    const left = harness.journeyEvents.find((event) => event.type === 'track_left');
    expect(left?.payload).toMatchObject({ stall_ms: STALL_MS, stall_cause: 'network' });
  });

  it('ends track_left as an error when the track fails for good', async () => {
    const harness = harnessOf();
    await listenTo(harness, 'a');
    harness.engine.emit({ type: 'failed', reason: 'decode' });

    const left = harness.journeyEvents.find((event) => event.type === 'track_left');
    expect(left?.payload).toMatchObject({ no_error: false, completed: false });
  });

  it('sends no audio_audible for a request that was paused before any sound', async () => {
    const harness = harnessOf();
    harness.player.playTracks([trackOf('a')], 0);
    await settle();
    harness.player.pause();
    harness.engine.emit({ type: 'playing' });

    expect(types(harness)).toEqual(['play_requested']);
  });

  it('ends the app_opened journey as queue_restored with the steps it measured', async () => {
    const harness = harnessOf();
    harness.opened.journey = new Journey('app_opened', {
      nowMs: () => harness.clock.at,
      newCorrelationId: () => 'opened-1',
    });
    harness.clock.at += OPEN_TO_RESTORE_MS;
    harness.library.tracks = [trackOf('a'), trackOf('b')];
    harness.restore.from = {
      trackIds: ['a', 'b'],
      naturalOrder: ['a', 'b'],
      currentIndex: 1,
      positionMs: SAVED_POSITION_MS,
      shuffled: false,
      repeat: 'off',
      source: null,
      currentTrack: trackOf('b'),
      currentUnavailable: false,
    };
    harness.player.start();
    await settle();

    const restored = harness.journeyEvents.find((event) => event.type === 'queue_restored');
    expect(restored?.correlation_id).toBe('opened-1');
    expect(restored?.payload).toMatchObject({
      same_track: true,
      position_ms: SAVED_POSITION_MS,
      elapsed_ms: OPEN_TO_RESTORE_MS,
    });
  });

  it('sends nothing for a queue that was never saved', async () => {
    const harness = harnessOf();
    harness.player.start();
    await settle();
    expect(types(harness)).toEqual([]);
  });
});
