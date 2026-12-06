import { State } from 'react-native-track-player';

import { signInTestUser } from '@testing/signInTestUser';
import { testTelemetry } from '@testing/testServices';
import { parseJson } from '@testing/typedDoubles';

import {
  resetPlaybackHealth,
  flushPlaybackHealth,
  testStores,
} from '@features/playback/__tests__/fakes';
import {
  createPlayStartTiming,
  type PlayStartTiming,
  type PlayTrigger,
} from '@features/playback/adapters/native/playStartTiming';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

const { __http } = require('@testing/doubles/fetch.js');

const EVENTS = EVENT_ROUTES;
const SILENT_MS = 1200;
const GIVE_UP_MS = 60_000;

let timing: PlayStartTiming;

function markPlayRequested(trigger: PlayTrigger): void {
  timing.markPlayRequested(trigger);
}

function notePlaybackState(state: State | undefined): void {
  timing.notePlaybackState(state);
}

function resetPlayStartTiming(): void {
  timing.reset();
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

function sentPlayStarts(): Record<string, unknown>[] {
  return __http.requests
    .filter((r: SentRequest) => r.method === 'POST' && isEventPath(r.path))
    .map((r: SentRequest) => parseJson<SentEvent>(r.body ?? '{}'))
    .filter((body: SentEvent) => body.type === 'play_start')
    .map((body: SentEvent) => body.payload);
}

function sentHealth(): Record<string, unknown>[] {
  return __http.requests
    .filter((r: SentRequest) => r.method === 'POST' && isEventPath(r.path))
    .map((r: SentRequest) => parseJson<SentEvent>(r.body ?? '{}'))
    .filter((body: SentEvent) => body.type === 'playback_health')
    .map((body: SentEvent) => body.payload);
}

async function waitMs(ms: number): Promise<void> {
  await jest.advanceTimersByTimeAsync(ms);
}

beforeEach(async () => {
  await signInTestUser();
  __http.reply(EVENTS, { status: 202 });
  timing = createPlayStartTiming(testStores().health, testTelemetry);
  resetPlaybackHealth();
  jest.useFakeTimers();
});

afterEach(() => {
  jest.useRealTimers();
  resetPlayStartTiming();
});

describe('play_start: time from a play request until the player reports playing', () => {
  it('sends one event with the silent wait, the trigger, and cold for the first start', async () => {
    markPlayRequested('remote');
    await waitMs(SILENT_MS);
    notePlaybackState(State.Playing);
    await waitMs(0);

    expect(sentPlayStarts()).toEqual([
      expect.objectContaining({
        outcome: 'playing',
        trigger: 'remote',
        cold: true,
        start_ms: SILENT_MS,
      }),
    ]);
  });

  it('marks later starts as warm', async () => {
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    notePlaybackState(State.Paused);
    markPlayRequested('resume');
    await waitMs(SILENT_MS);
    notePlaybackState(State.Playing);
    await waitMs(0);

    expect(sentPlayStarts().map((p) => p.cold)).toEqual([true, false]);
  });

  it('counts a retry while still silent from the first request', async () => {
    markPlayRequested('play');
    await waitMs(SILENT_MS);
    markPlayRequested('play');
    await waitMs(SILENT_MS);
    notePlaybackState(State.Playing);
    await waitMs(0);

    expect(sentPlayStarts()).toEqual([
      expect.objectContaining({ start_ms: SILENT_MS + SILENT_MS }),
    ]);
  });

  it('ignores a remote play or resume while audio is already playing', async () => {
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    markPlayRequested('remote');
    markPlayRequested('resume');
    await waitMs(GIVE_UP_MS);

    expect(sentPlayStarts()).toHaveLength(1);
  });

  it('measures a switch to a new track while another one plays', async () => {
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    markPlayRequested('queue');
    notePlaybackState(State.Loading);
    await waitMs(SILENT_MS);
    notePlaybackState(State.Playing);
    await waitMs(0);

    expect(sentPlayStarts()).toEqual([
      expect.objectContaining({ trigger: 'play' }),
      expect.objectContaining({ trigger: 'queue', cold: false, start_ms: SILENT_MS }),
    ]);
  });

  it('reports never_started when buffering never turns into playing', async () => {
    markPlayRequested('remote');
    notePlaybackState(State.Buffering);
    await waitMs(GIVE_UP_MS);

    expect(sentPlayStarts()).toEqual([
      expect.objectContaining({ outcome: 'never_started', start_ms: GIVE_UP_MS }),
    ]);
  });

  it('drops a pending start on sign-out, so no event is sent for the next account', async () => {
    markPlayRequested('play');
    resetPlayStartTiming();
    await waitMs(GIVE_UP_MS);

    expect(sentPlayStarts()).toEqual([]);
  });
});

describe('play_start step timings', () => {
  const URLS_MS = 120;
  const READY_MS = 700;
  const PLAYING_MS = 900;

  it('times the audio-urls response, the player ready state and the audible start from the tap', async () => {
    markPlayRequested('play');
    await waitMs(URLS_MS);
    timing.noteUrlsResolved();
    timing.noteLocal(false);
    await waitMs(READY_MS - URLS_MS);
    notePlaybackState(State.Ready);
    await waitMs(PLAYING_MS - READY_MS);
    notePlaybackState(State.Playing);
    await waitMs(0);

    expect(sentPlayStarts()).toEqual([
      expect.objectContaining({
        start_ms: PLAYING_MS,
        urls_ms: URLS_MS,
        ready_ms: READY_MS,
        local: false,
        prefetched: false,
        acquired: false,
      }),
    ]);
  });

  it('keeps the first audio-urls and ready marks when they repeat', async () => {
    markPlayRequested('play');
    await waitMs(URLS_MS);
    timing.noteUrlsResolved();
    notePlaybackState(State.Ready);
    await waitMs(READY_MS);
    timing.noteUrlsResolved();
    notePlaybackState(State.Ready);
    notePlaybackState(State.Playing);
    await waitMs(0);

    expect(sentPlayStarts()).toEqual([
      expect.objectContaining({ urls_ms: URLS_MS, ready_ms: URLS_MS }),
    ]);
  });

  it('omits the steps it never saw and says a downloaded file played locally', async () => {
    markPlayRequested('queue');
    timing.noteLocal(true);
    notePlaybackState(State.Playing);
    await waitMs(0);

    const [sent] = sentPlayStarts();
    expect(sent).toMatchObject({ local: true, start_ms: 0 });
    expect(sent).not.toHaveProperty('urls_ms');
    expect(sent).not.toHaveProperty('ready_ms');
    expect(sent).not.toHaveProperty('acquire_ms');
  });

  it('ignores marks that arrive while no start is pending', async () => {
    timing.noteUrlsResolved();
    timing.noteLocal(true);
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    await waitMs(0);

    const [sent] = sentPlayStarts();
    expect(sent).toMatchObject({ local: false });
    expect(sent).not.toHaveProperty('urls_ms');
  });

  it('carries only counts, flags and names: no track, user or url content', async () => {
    markPlayRequested('play');
    timing.noteUrlsResolved();
    notePlaybackState(State.Ready);
    notePlaybackState(State.Playing);
    await waitMs(0);

    expect(sentPlayStarts().map((payload) => Object.keys(payload).sort())).toEqual([
      [
        'acquired',
        'cold',
        'local',
        'outcome',
        'prefetched',
        'ready_ms',
        'session_id',
        'start_ms',
        'trigger',
        'urls_ms',
      ],
    ]);
  });
});

describe('play_attempt, play_ok and the fast or slow start: the play-a-song SLI in the health tally', () => {
  const FAST_MS = 500;
  const SLOW_MS = 3000;

  async function healthAfter(run: () => Promise<void>): Promise<Record<string, unknown>[]> {
    await run();
    flushPlaybackHealth();
    await waitMs(0);
    return sentHealth();
  }

  it('counts an attempt that reaches audio quickly as ok and fast', async () => {
    const health = await healthAfter(async () => {
      markPlayRequested('play');
      await waitMs(FAST_MS);
      notePlaybackState(State.Playing);
    });

    expect(health).toEqual([
      expect.objectContaining({
        play_attempt: 1,
        play_ok: 1,
        play_start_fast: 1,
        play_start_slow: 0,
      }),
    ]);
  });

  it('counts an attempt that takes long as ok and slow', async () => {
    const health = await healthAfter(async () => {
      markPlayRequested('play');
      await waitMs(SLOW_MS);
      notePlaybackState(State.Playing);
    });

    expect(health).toEqual([
      expect.objectContaining({
        play_attempt: 1,
        play_ok: 1,
        play_start_fast: 0,
        play_start_slow: 1,
      }),
    ]);
  });

  it('counts an attempt that never reaches audio as an attempt only', async () => {
    const health = await healthAfter(async () => {
      markPlayRequested('play');
      await waitMs(GIVE_UP_MS);
    });

    expect(health).toEqual([
      expect.objectContaining({
        play_attempt: 1,
        play_ok: 0,
        play_start_fast: 0,
        play_start_slow: 0,
      }),
    ]);
  });

  it('counts a retry while still silent once, like the play_start event', async () => {
    const health = await healthAfter(async () => {
      markPlayRequested('play');
      markPlayRequested('play');
      notePlaybackState(State.Playing);
    });

    expect(health).toEqual([expect.objectContaining({ play_attempt: 1, play_ok: 1 })]);
  });
});
