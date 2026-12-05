import { ApiError, NetworkError, RETRY_TAIL } from '@shared/failure';
import {
  failureTail,
  libraryFailureAlert,
  logTrackMutationFailure,
  trackNotFoundAlert,
} from '@features/library/core/errors';
import { asTrackId } from '@shared/catalog';

const CONFLICT = 409;

describe('failureTail — the closing ask of a failure Alert', () => {
  it('asks to sign in for an auth failure and to try again for everything else', () => {
    expect(failureTail('auth')).toBe('Sign in again, then retry.');
    for (const failure of ['network', 'not-found', 'server', 'unknown'] as const) {
      expect(failureTail(failure)).toBe(RETRY_TAIL);
    }
  });
});

describe('libraryFailureAlert — the payload carries the surface, the title as given, the lead then the closing ask', () => {
  it.each([
    ['auth', 'Could not remove the track. Sign in again, then retry.'],
    ['network', 'Could not remove the track. Please try again.'],
    ['server', 'Could not remove the track. Please try again.'],
    ['not-found', 'Could not remove the track. Please try again.'],
    ['unknown', 'Could not remove the track. Please try again.'],
  ] as const)('a %s failure gives "%s"', (failure, message) => {
    expect(
      libraryFailureAlert(
        'library.delete_track',
        'Delete failed',
        'Could not remove the track.',
        failure,
      ),
    ).toEqual({ surface: 'library.delete_track', title: 'Delete failed', message });
  });
});

const SECRET = 'bearer-eyJ-private-search-term';
const SERVER_ERROR = 500;
const trackId = asTrackId('t1');
function deleteEndpoint(): string {
  return 'DELETE /v1/tracks/t1';
}

let warn: jest.Mock;

beforeEach(() => {
  warn = jest.fn();
});

function loggedText(): string {
  return JSON.stringify(warn.mock.calls, (_key, value: unknown) =>
    value instanceof Error ? `${value.name}: ${value.message} ${value.stack ?? ''}` : value,
  );
}

describe('logTrackMutationFailure carries triage fields and nothing the error dragged in', () => {
  it('omits the message of the caught ApiError, which can hold a server message', () => {
    logTrackMutationFailure(
      warn,
      'delete track',
      deleteEndpoint,
      trackId,
      new ApiError(SERVER_ERROR, SECRET),
    );

    expect(loggedText()).not.toContain(SECRET);
  });

  it('omits the message and stack of a plain Error', () => {
    logTrackMutationFailure(warn, 'delete track', deleteEndpoint, trackId, new Error(SECRET));

    expect(loggedText()).not.toContain(SECRET);
  });

  it('logs status, code, failure class and correlation id for an ApiError', () => {
    const error = new ApiError(CONFLICT, 'conflict', 'catalog.track_already_in_playlist', 'corr-1');

    logTrackMutationFailure(warn, 'delete track', deleteEndpoint, trackId, error);

    expect(warn).toHaveBeenCalledWith('[library] delete track failed', {
      trackId: 't1',
      endpoint: 'DELETE /v1/tracks/t1',
      status: 409,
      code: 'catalog.track_already_in_playlist',
      failure: 'unknown',
      corr_id: 'corr-1',
    });
  });

  it('logs the failure class and correlation id for a NetworkError, which has no status', () => {
    const error = new NetworkError('timeout', `API ${SECRET} timed out`, 'corr-2');

    logTrackMutationFailure(
      warn,
      'retry acquisition',
      () => 'POST /v1/tracks/t1/retry',
      trackId,
      error,
    );

    expect(warn).toHaveBeenCalledWith('[library] retry acquisition failed', {
      trackId: 't1',
      endpoint: 'POST /v1/tracks/t1/retry',
      failure: 'network',
      corr_id: 'corr-2',
    });
  });

  it('logs a plain Error as an unclassified failure with no status or correlation id', () => {
    logTrackMutationFailure(warn, 'delete track', deleteEndpoint, trackId, new Error('boom'));

    expect(warn).toHaveBeenCalledWith('[library] delete track failed', {
      trackId: 't1',
      endpoint: 'DELETE /v1/tracks/t1',
      failure: 'unknown',
    });
  });

  it('reads no field off a thrown string, object or nothing at all', () => {
    const unclassified = {
      trackId: 't1',
      endpoint: 'DELETE /v1/tracks/t1',
      failure: 'unknown',
    };

    logTrackMutationFailure(warn, 'delete track', deleteEndpoint, trackId, SECRET);
    logTrackMutationFailure(warn, 'delete track', deleteEndpoint, trackId, {
      status: 500,
      code: SECRET,
      correlationId: SECRET,
    });
    logTrackMutationFailure(warn, 'delete track', deleteEndpoint, trackId, undefined);

    expect(loggedText()).not.toContain(SECRET);
    const unclassifiedLog = ['[library] delete track failed', unclassified];
    expect(warn.mock.calls).toEqual([unclassifiedLog, unclassifiedLog, unclassifiedLog]);
  });

  it('strips a query string an endpoint builder puts in the path', () => {
    logTrackMutationFailure(
      warn,
      'delete track',
      (id) => `DELETE /v1/tracks/${id}?q=${SECRET}`,
      trackId,
      new ApiError(SERVER_ERROR, 'internal'),
    );

    expect(loggedText()).not.toContain(SECRET);
    expect(warn).toHaveBeenCalledWith(
      '[library] delete track failed',
      expect.objectContaining({ endpoint: 'DELETE /v1/tracks/t1' }),
    );
  });
});

describe('trackNotFoundAlert', () => {
  it('builds the exact payload for the track', () => {
    expect(trackNotFoundAlert(asTrackId('track-1'))).toEqual({
      surface: 'library.track_not_found',
      title: 'Track not found',
      message: 'This track is no longer in your library.',
      trackId: 'track-1',
    });
  });

  it('carries the id it was given', () => {
    expect(trackNotFoundAlert(asTrackId('track-2'))).toEqual({
      surface: 'library.track_not_found',
      title: 'Track not found',
      message: 'This track is no longer in your library.',
      trackId: 'track-2',
    });
  });
});
