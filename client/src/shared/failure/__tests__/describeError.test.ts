import {
  ApiError,
  ContractError,
  HTTP_CLIENT_ERROR_STATUS,
  HTTP_SERVER_ERROR_STATUS,
  HTTP_TOO_MANY_REQUESTS,
  NetworkError,
  RETRY_TAIL,
  describeError,
} from '@shared/failure';

const RETRY_WORDING_PATTERN = /try again/i;

describe('describeError — network vs 5xx vs generic', () => {
  it('maps a transport failure to the offline copy', () => {
    expect(describeError(new NetworkError('transport', 'the API is unreachable'))).toEqual({
      title: 'No connection',
      body: 'Check your connection and try again.',
    });
  });

  it('maps a 5xx ApiError to the server copy with the shared retry tail', () => {
    expect(describeError(new ApiError(HTTP_SERVER_ERROR_STATUS, 'Internal error'))).toEqual({
      title: 'Something went wrong',
      body: `Something went wrong on our end. ${RETRY_TAIL}`,
    });
  });

  it('maps a 429 ApiError to a rate-limit copy that asks the user to wait', () => {
    expect(describeError(new ApiError(HTTP_TOO_MANY_REQUESTS, 'Too many requests'))).toEqual({
      title: 'Too many requests',
      body: 'You are doing that too often. Wait a moment, then try again.',
    });
  });

  it('maps a permanent 4xx ApiError to a copy with no retry tail', () => {
    const copy = describeError(new ApiError(HTTP_CLIENT_ERROR_STATUS, 'Bad request'));

    expect(copy).toEqual({
      title: 'Something went wrong',
      body: 'We could not complete that request.',
    });
    expect(copy.body).not.toMatch(RETRY_WORDING_PATTERN);
  });

  it('maps an Error without a status to the generic copy', () => {
    expect(describeError(new Error('unexpected'))).toEqual({
      title: 'Something went wrong',
      body: `Something went wrong. ${RETRY_TAIL}`,
    });
  });

  it('maps a non-Error thrown value to the generic copy', () => {
    expect(describeError('boom')).toEqual({
      title: 'Something went wrong',
      body: `Something went wrong. ${RETRY_TAIL}`,
    });
  });
});

describe('describeError — a query string cannot masquerade as a transport failure', () => {
  it('maps a 5xx ApiError whose path contains "network" to the server copy', () => {
    expect(
      describeError(
        new ApiError(HTTP_SERVER_ERROR_STATUS, 'API /v1/discovery/search?q=network returned 500'),
      ),
    ).toEqual({
      title: 'Something went wrong',
      body: `Something went wrong on our end. ${RETRY_TAIL}`,
    });
  });
});

describe('describeError — a response this build can no longer decode', () => {
  it('maps a ContractError to an update prompt instead of the generic copy', () => {
    expect(describeError(new ContractError('GET /v1/tracks', 'expected an object'))).toEqual({
      title: 'Update required',
      body: 'This version of Altune is out of date. Update the app to continue.',
    });
  });

  it('never asks a ContractError to be retried — no retry can reach a shape this build reads', () => {
    const { body } = describeError(new ContractError('GET /v1/tracks', 'expected an object'));

    expect(body).not.toContain(RETRY_TAIL);
  });

  it('maps a ContractError whose detail quotes an enum containing "timeout" to the update prompt', () => {
    const rejectedEnumValue = new ContractError(
      'discovery.providers[0].status',
      'not one of ok, timeout, error, rate_limited, circuit_open',
    );

    expect(describeError(rejectedEnumValue).title).toBe('Update required');
  });

  it('does not classify a non-Error object merely named ContractError', () => {
    expect(describeError({ name: 'ContractError', message: 'x' })).toEqual({
      title: 'Something went wrong',
      body: `Something went wrong. ${RETRY_TAIL}`,
    });
  });
});

describe('RETRY_TAIL', () => {
  it('is the single source of the retry sentence', () => {
    expect(RETRY_TAIL).toBe('Please try again.');
  });
});

describe('describeError — an ApiError is never a transport failure', () => {
  const HTTP_BAD_REQUEST = 400;

  it('refuses an ApiError whose message looks like a network failure', () => {
    const err = new ApiError(HTTP_BAD_REQUEST, 'network down');
    expect(describeError(err).title).not.toBe('No connection');
  });
});

describe('describeError — codes whose server kind would hide the fix get their own copy', () => {
  it.each([
    ['catalog.batch_too_large', 'Too many tracks at once', 'Pick fewer tracks and try again.'],
    [
      'playback.queue_too_long',
      'Queue is too long',
      'Remove some tracks from the queue, then try again.',
    ],
    [
      'acquisition.retry_not_failed',
      'Nothing to retry',
      'This track has not failed, so there is nothing to retry.',
    ],
    [
      'acquisition.reacquire_not_ready',
      'Not ready yet',
      "This track isn't ready to re-download yet. Try again in a minute.",
    ],
    [
      'discovery.provider_rate_limited',
      'Music source is busy',
      'The music source is busy. Try again in a minute.',
    ],
  ] as const)('%s says what happened and what to do', (code, title, body) => {
    const status = 400;
    expect(describeError(new ApiError(status, 'x', code))).toEqual({ title, body });
  });

  it('keeps the specific copy when an action is named', () => {
    const status = 400;
    expect(
      describeError(new ApiError(status, 'x', 'catalog.batch_too_large'), 'add the tracks'),
    ).toEqual({
      title: 'Too many tracks at once',
      body: 'Pick fewer tracks and try again.',
    });
  });
});
