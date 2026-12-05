import { act, renderHook as renderHookBare, waitFor } from '@testing-library/react-native';

import { NetworkError } from '@shared/failure';
import {
  asTrackId,
  trackKey,
  type PlaybackErrorKind,
  type PlaybackTrack,
  type TrackKey,
} from '@shared/catalog';

import { signInTestUser } from '@testing/signInTestUser';
import { expectType, type IsAssignable, type Not } from '@testing/typeAssertions';

import {
  clearPlaybackError as clearPlaybackErrorOn,
  reportLoadFailure as reportLoadFailureOn,
  reportPlaybackError as reportPlaybackErrorOn,
} from '@features/playback/core/playbackErrorStore';
import { usePlaybackErrorFor } from '@features/playback/view/usePlaybackErrorFor';
import {
  resetPlaybackHealth,
  flushPlaybackHealth,
  testStores,
  withNativePlayback,
} from '@features/playback/__tests__/fakes';
import { libraryTrack } from '@features/playback/__tests__/fixtures';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import { EVENT_ROUTES } from '@testing/eventRoutes';
function renderHook<Result>(callback: () => Result) {
  return renderHookBare(callback, { wrapper: withNativePlayback });
}

function reportPlaybackError(key: TrackKey, kind: PlaybackErrorKind, message: string): void {
  reportPlaybackErrorOn(testStores().error, key, kind, message);
}

function clearPlaybackError(): void {
  clearPlaybackErrorOn(testStores().error);
}

function reportLoadFailure(track: PlaybackTrack, err: unknown, message?: string): void {
  if (message === undefined) reportLoadFailureOn(testStores(), track, err);
  else reportLoadFailureOn(testStores(), track, err, message);
}

const { __http } = require('@testing/doubles/fetch.js');
const HEALTH_ROUTE = EVENT_ROUTES;
const HTTP_ACCEPTED = 202;
const OVERSIZED_MESSAGE_LENGTH = 200_000;
const MESSAGE_CAP_UPPER_BOUND = 600;
const SECRET_FRAGMENTS_PATTERN = /abc123|zzz999|kkk/;
const TOKEN_FRAGMENT_PATTERN = /abc\.def/;

const FAILED_KEY = trackKey(libraryTrack());
const OTHER_KEY = trackKey(
  libraryTrack({ source: { kind: 'library', trackId: asTrackId('trk-2') } }),
);

afterEach(() => {
  testStores().error.getState().clear();
});

describe('playbackErrorStore — recording and clearing a track error', () => {
  it('records the failing key, its kind and its message', () => {
    reportPlaybackError(FAILED_KEY, 'network', 'Could not load this track');

    expect(testStores().error.getState().key).toBe(FAILED_KEY);
    expect(testStores().error.getState().kind).toBe('network');
    expect(testStores().error.getState().message).toBe('Could not load this track');
  });

  it('clears the key, the kind and the message', () => {
    reportPlaybackError(FAILED_KEY, 'unknown', 'Could not load this track');

    clearPlaybackError();

    expect(testStores().error.getState().key).toBeNull();
    expect(testStores().error.getState().kind).toBeNull();
    expect(testStores().error.getState().message).toBeNull();
  });
});

describe('usePlaybackErrorFor — the failure a given track should show', () => {
  it('returns the message when the reported key matches', () => {
    reportPlaybackError(FAILED_KEY, 'unknown', 'Could not load this track');

    const { result } = renderHook(() => usePlaybackErrorFor(FAILED_KEY));

    expect(result.current?.message).toBe('Could not load this track');
  });

  it('returns the kind, so one message can be shown for two different failures', () => {
    reportPlaybackError(FAILED_KEY, 'not_found', 'Could not load this track');

    const { result } = renderHook(() => usePlaybackErrorFor(FAILED_KEY));
    const gone = result.current;

    act(() => reportPlaybackError(FAILED_KEY, 'network', 'Could not load this track'));

    expect(gone?.kind).toBe('not_found');
    expect(result.current?.kind).toBe('network');
    expect(result.current?.message).toBe(gone?.message);
  });

  it('keeps the same reference while the stored failure does not change', () => {
    reportPlaybackError(FAILED_KEY, 'network', 'Could not load this track');

    const { result, rerender } = renderHook(() => usePlaybackErrorFor(FAILED_KEY));
    const first = result.current;
    rerender(undefined);

    expect(result.current).toBe(first);
  });

  it('returns null for a different track than the one that failed', () => {
    reportPlaybackError(FAILED_KEY, 'unknown', 'Could not load this track');

    const { result } = renderHook(() => usePlaybackErrorFor(OTHER_KEY));

    expect(result.current).toBeNull();
  });

  it('returns null when the queried key is null', () => {
    reportPlaybackError(FAILED_KEY, 'unknown', 'Could not load this track');

    const { result } = renderHook(() => usePlaybackErrorFor(null));

    expect(result.current).toBeNull();
  });
});

describe('reportPlaybackError — secrets in a native error message are redacted before storing', () => {
  const SIGNED_URL =
    'https://audio.altune.example/tracks/trk-1.m4a?X-Amz-Credential=AKIAEXAMPLE&X-Amz-Signature=deadbeefcafe&token=s3cr3t-token';

  function storedMessage(message: string): string | null {
    reportPlaybackError(FAILED_KEY, 'unknown', message);
    return testStores().error.getState().message;
  }

  it('redacts a whole signed URL, including its query-string token, in what the UI reads', () => {
    reportPlaybackError(
      FAILED_KEY,
      'unknown',
      `Source error: Response code: 403 for ${SIGNED_URL}`,
    );

    const { result } = renderHook(() => usePlaybackErrorFor(FAILED_KEY));

    expect(result.current?.message).toBe('Source error: Response code: 403 for [redacted url]');
  });

  it('redacts a bearer token and a raw JWT', () => {
    const jwt = 'eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ1c2VyIn0.c2lnbmF0dXJl';

    const message = storedMessage(`request failed (Authorization: Bearer ${jwt}) jwt ${jwt}`);

    expect(message).not.toContain('eyJ');
    expect(message).not.toContain('c2lnbmF0dXJl');
  });

  it('redacts a scheme-less query string and named secret fields', () => {
    const message = storedMessage(
      'cannot open audio.altune.example/t.m4a?sig=abc123&exp=99 (signature: zzz999, api_key=kkk)',
    );

    expect(message).not.toMatch(SECRET_FRAGMENTS_PATTERN);
    expect(message).toContain('audio.altune.example/t.m4a?[redacted]');
  });

  it('redacts through the store action itself, not only the helper', () => {
    testStores().error.getState().report(FAILED_KEY, 'unknown', `failed ${SIGNED_URL}`);

    expect(testStores().error.getState().message).toBe('failed [redacted url]');
  });

  it('leaves an ordinary message untouched', () => {
    expect(storedMessage('Could not load this track')).toBe('Could not load this track');
  });

  it('caps an oversized native message so redaction stays cheap', () => {
    const message = storedMessage(`token=abc ${'a'.repeat(OVERSIZED_MESSAGE_LENGTH)}`);

    expect(message?.length).toBeLessThan(MESSAGE_CAP_UPPER_BOUND);
    expect(message).not.toContain('abc');
  });
});

describe('playback error key branding', () => {
  it('refuses a bare string where a TrackKey belongs', () => {
    expectType<Not<IsAssignable<string, Parameters<typeof reportPlaybackError>[0]>>>();
    expectType<Not<IsAssignable<string, Parameters<typeof usePlaybackErrorFor>[0]>>>();
  });
});

describe('reportLoadFailure — one log line and one health count per load failure', () => {
  let logged: RecordedLogs;

  beforeEach(() => {
    resetPlaybackHealth();
    __http.reply(HEALTH_ROUTE, { status: HTTP_ACCEPTED });
    logged = recordLogs();
  });

  it('logs one redacted [playback] warn and still sets the store', () => {
    reportLoadFailure(libraryTrack(), new Error('boom https://x.test/a?token=abc.def'), 'Custom');

    expect(logged.warnings).toHaveLength(1);
    expect(logged.warnings).toContainEqual([
      '[playback] track load failed',
      {
        kind: 'unknown',
        error: { kind: 'unknown', message: expect.not.stringMatching(TOKEN_FRAGMENT_PATTERN) },
      },
    ]);
    expect(testStores().error.getState().key).toBe(FAILED_KEY);
    expect(testStores().error.getState().kind).toBe('unknown');
    expect(testStores().error.getState().message).toBe('Custom');
  });

  it('counts the classified kind once in the playback health tally', async () => {
    await signInTestUser();
    reportLoadFailure(libraryTrack(), new NetworkError('timeout', 'timed out'));
    flushPlaybackHealth();

    await waitFor(() => expect(__http.countFor(HEALTH_ROUTE)).toBe(1));
    expect(JSON.parse(__http.last().body)).toMatchObject({
      type: 'playback_health',
      payload: { playback_failed_network: 1 },
    });
  });
});
