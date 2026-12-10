import { State } from 'react-native-track-player';

import { signInTestUser } from '@testing/signInTestUser';
import { testTelemetry } from '@testing/test/services';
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

const FAKE_NOW_MS = Date.UTC(2026, 0, 1);
const LAUNCH_AGE_MS = 4000;
const POSITION_STEP_MS = 100;
const POLL_MS = 250;
const PROGRESS_WINDOW_MS = 5000;

let timing: PlayStartTiming;
let renewing = false;
let reads = 0;
let stalled = false;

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
  jest.useFakeTimers();
  jest.setSystemTime(FAKE_NOW_MS);
  __http.reply(EVENTS, { status: 202 });
  renewing = false;
  reads = 0;
  stalled = false;
  timing = createPlayStartTiming(testStores().health, testTelemetry, {
    launchedAt: Date.now() - LAUNCH_AGE_MS,
    isSessionRenewing: () => renewing,
    readPositionMs: () => Promise.resolve(stalled ? 0 : (reads += 1) * POSITION_STEP_MS),
  });
  resetPlaybackHealth();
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
    await waitMs(POLL_MS);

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
    await waitMs(POLL_MS);

    expect(sentPlayStarts().map((p) => p.cold)).toEqual([true, false]);
  });

  it('counts a retry while still silent from the first request', async () => {
    markPlayRequested('play');
    await waitMs(SILENT_MS);
    markPlayRequested('play');
    await waitMs(SILENT_MS);
    notePlaybackState(State.Playing);
    await waitMs(POLL_MS);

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
    await waitMs(POLL_MS);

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
    await waitMs(POLL_MS);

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
    await waitMs(POLL_MS);

    expect(sentPlayStarts()).toEqual([
      expect.objectContaining({ urls_ms: URLS_MS, ready_ms: URLS_MS }),
    ]);
  });

  it('omits the steps it never saw and says a downloaded file played locally', async () => {
    markPlayRequested('queue');
    timing.noteLocal(true);
    notePlaybackState(State.Playing);
    await waitMs(POLL_MS);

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
    await waitMs(POLL_MS);

    const [sent] = sentPlayStarts();
    expect(sent).toMatchObject({ local: false });
    expect(sent).not.toHaveProperty('urls_ms');
  });

  it('carries only counts, flags and names: no track, user or url content', async () => {
    markPlayRequested('play');
    timing.noteUrlsResolved();
    notePlaybackState(State.Ready);
    notePlaybackState(State.Playing);
    await waitMs(POLL_MS);

    expect(sentPlayStarts().map((payload) => Object.keys(payload).sort())).toEqual([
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
});

describe('play_start launch, session, setup, route and progress splits', () => {
  it('says how long after launch the first tap came, and that only the first is first', async () => {
    await waitMs(SILENT_MS);
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    await waitMs(POLL_MS);
    notePlaybackState(State.Paused);
    markPlayRequested('resume');
    notePlaybackState(State.Playing);
    await waitMs(POLL_MS);

    expect(sentPlayStarts()).toEqual([
      expect.objectContaining({
        first_play_since_launch: true,
        since_launch_ms: LAUNCH_AGE_MS + SILENT_MS,
      }),
      expect.objectContaining({
        first_play_since_launch: false,
        since_launch_ms: LAUNCH_AGE_MS + SILENT_MS + POLL_MS,
      }),
    ]);
  });

  it('keeps first-play across a sign-out, since it counts the app launch', async () => {
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    resetPlayStartTiming();
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    await waitMs(POLL_MS);

    expect(sentPlayStarts().map((p) => p.first_play_since_launch)).toEqual([false]);
  });

  it('records whether the session was renewing when the tap came, not when audio began', async () => {
    renewing = true;
    markPlayRequested('play');
    renewing = false;
    notePlaybackState(State.Playing);
    await waitMs(POLL_MS);

    expect(sentPlayStarts()).toEqual([expect.objectContaining({ session_restoring: true })]);
  });

  it('records that the player had to be set up for this play', async () => {
    markPlayRequested('play');
    timing.noteSetupNeeded();
    notePlaybackState(State.Playing);
    await waitMs(POLL_MS);

    expect(sentPlayStarts()).toEqual([expect.objectContaining({ setup_needed: true })]);
  });

  it('says setup was not needed when nothing reported it, and the route as unknown', async () => {
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    await waitMs(POLL_MS);

    expect(sentPlayStarts()).toEqual([
      expect.objectContaining({ setup_needed: false, route: 'unknown' }),
    ]);
  });

  it('times from playing to the first advance of the position, apart from start_ms', async () => {
    markPlayRequested('play');
    await waitMs(SILENT_MS);
    notePlaybackState(State.Playing);
    await waitMs(POLL_MS);

    expect(sentPlayStarts()).toEqual([
      expect.objectContaining({ start_ms: SILENT_MS, progress_ms: POLL_MS }),
    ]);
  });

  it('sends without progress_ms when the position never advances in the window', async () => {
    stalled = true;
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    await waitMs(PROGRESS_WINDOW_MS - 1);
    const early = sentPlayStarts();
    await waitMs(1);

    expect(early).toEqual([]);
    expect(sentPlayStarts()).toEqual([expect.objectContaining({ outcome: 'playing' })]);
    expect(sentPlayStarts()[0]).not.toHaveProperty('progress_ms');
  });

  it('sends without progress_ms when the user pauses inside the window', async () => {
    stalled = true;
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    notePlaybackState(State.Paused);
    await waitMs(0);

    expect(sentPlayStarts()).toEqual([expect.objectContaining({ outcome: 'playing' })]);
    expect(sentPlayStarts()[0]).not.toHaveProperty('progress_ms');
  });

  it('sends without progress_ms when a new play supersedes it inside the window', async () => {
    stalled = true;
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    markPlayRequested('queue');
    await waitMs(0);

    expect(sentPlayStarts()).toEqual([expect.objectContaining({ trigger: 'play' })]);
    expect(sentPlayStarts()[0]).not.toHaveProperty('progress_ms');
  });

  it('sends nothing for the window of a start that sign-out dropped', async () => {
    stalled = true;
    markPlayRequested('play');
    notePlaybackState(State.Playing);
    resetPlayStartTiming();
    await waitMs(PROGRESS_WINDOW_MS);

    expect(sentPlayStarts()).toEqual([]);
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
