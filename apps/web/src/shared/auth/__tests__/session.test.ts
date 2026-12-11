import type { AuthSession } from '@shared/auth/core/authTypes';
import { AuthApiError } from '@shared/auth/core/authTypes';
import {
  isDefinitiveRefusal,
  isFresh,
  isSameSession,
  MIN_RENEWAL_DELAY_MS,
  readSession,
  renewalDelayMs,
} from '@shared/auth/core/session';
import { tokenBodyFactory, userBodyFactory } from '@testing/factories';
import { describe, expect, it } from 'vitest';

const MS_PER_SECOND = 1000;
const NOW_S = 1_800_000_000;
const NOW_MS = NOW_S * MS_PER_SECOND;
const MARGIN_S = 90;
const ONE_HOUR_S = 3600;
const TWO_MINUTES_S = 120;
const ONE_DAY_MS = 86_400_000;
const STATUS_BAD_REQUEST = 400;
const STATUS_UNAUTHORIZED = 401;
const STATUS_TOO_MANY_REQUESTS = 429;
const STATUS_SERVER_ERROR = 500;

function session(accessToken: string, expiresAtS: number): AuthSession {
  return tokenBodyFactory.build({
    access_token: accessToken,
    expires_in: ONE_HOUR_S,
    expires_at: expiresAtS,
    user: userBodyFactory.build({ id: 'user-1', email: 'ada@example.com' }),
  });
}

describe('readSession', () => {
  it('reads the token, its expiry and the user from a token body', () => {
    const body = tokenBodyFactory.build({
      access_token: 'access-9',
      expires_in: ONE_HOUR_S,
      expires_at: NOW_S + ONE_HOUR_S,
      user: userBodyFactory.build({ id: 'user-9', email: 'grace@example.com' }),
    });

    expect(readSession(body, NOW_MS)).toEqual({
      access_token: 'access-9',
      expires_in: ONE_HOUR_S,
      expires_at: NOW_S + ONE_HOUR_S,
      token_type: 'bearer',
      user: { id: 'user-9', email: 'grace@example.com' },
    });
  });

  it('never carries a refresh token or any other field it does not need', () => {
    const body = tokenBodyFactory.build({
      refresh_token: 'refresh-secret',
      provider_token: 'provider-secret',
    });

    expect(JSON.stringify(readSession(body, NOW_MS))).not.toContain('secret');
  });

  it('dates an expiry the server left out from now plus expires_in', () => {
    const reply = { access_token: 'a', expires_in: TWO_MINUTES_S, user: { id: 'u' } };

    expect(readSession(reply, NOW_MS)?.expires_at).toBe(NOW_S + TWO_MINUTES_S);
  });

  it('defaults a missing expires_in to zero and always reads the bearer token type', () => {
    const read = readSession({ access_token: 'a', user: { id: 'u' } }, NOW_MS);

    expect(read).toMatchObject({ expires_in: 0, expires_at: NOW_S, token_type: 'bearer' });
  });

  it.each([
    ['not an object', 'text'],
    ['null', null],
    ['no access token', { user: { id: 'u' } }],
    ['an empty access token', { access_token: '', user: { id: 'u' } }],
    ['no user', { access_token: 'a' }],
    ['a user with no id', { access_token: 'a', user: { email: 'x@example.com' } }],
    ['a user that is not an object', { access_token: 'a', user: 'u' }],
  ])('reads nothing from %s', (_label, value) => {
    expect(readSession(value, NOW_MS)).toBeNull();
  });
});

describe('isFresh', () => {
  it('is fresh while more than 90 seconds remain', () => {
    expect(isFresh(session('a', NOW_S + MARGIN_S + 1), NOW_MS)).toBe(true);
  });

  it('is not fresh at 90 seconds remaining or fewer', () => {
    expect(isFresh(session('a', NOW_S + MARGIN_S), NOW_MS)).toBe(false);
    expect(isFresh(session('a', NOW_S), NOW_MS)).toBe(false);
  });
});

describe('renewalDelayMs', () => {
  it('waits until 90 seconds before expiry', () => {
    expect(renewalDelayMs(session('a', NOW_S + ONE_HOUR_S), NOW_MS)).toBe(
      (ONE_HOUR_S - MARGIN_S) * MS_PER_SECOND,
    );
  });

  it('never waits less than 30 seconds, so a bad expiry cannot spin', () => {
    expect(renewalDelayMs(session('a', NOW_S - ONE_HOUR_S), NOW_MS)).toBe(MIN_RENEWAL_DELAY_MS);
    expect(renewalDelayMs(session('a', NOW_S + MARGIN_S), NOW_MS)).toBe(MIN_RENEWAL_DELAY_MS);
  });
});

describe('renewalDelayMs cap', () => {
  it('never exceeds a day, since a longer timer overflows and fires at once', () => {
    const farFuture = session('a', NOW_S + ONE_HOUR_S * ONE_HOUR_S);

    expect(renewalDelayMs(farFuture, NOW_MS)).toBe(ONE_DAY_MS);
  });
});

describe('isSameSession', () => {
  it('treats two empty sessions as the same', () => {
    expect(isSameSession(null, null)).toBe(true);
  });

  it('tells an empty session from a held one', () => {
    expect(isSameSession(session('a', NOW_S), null)).toBe(false);
    expect(isSameSession(null, session('a', NOW_S))).toBe(false);
  });

  it('compares sessions by their access token', () => {
    expect(isSameSession(session('a', NOW_S), session('a', NOW_S + 1))).toBe(true);
    expect(isSameSession(session('a', NOW_S), session('b', NOW_S))).toBe(false);
  });
});

describe('isDefinitiveRefusal', () => {
  it.each([
    [STATUS_BAD_REQUEST, true],
    [STATUS_UNAUTHORIZED, true],
    [STATUS_SERVER_ERROR, false],
    [STATUS_TOO_MANY_REQUESTS, false],
  ])('judges an auth api error with status %i definitive: %s', (status, definitive) => {
    expect(isDefinitiveRefusal(new AuthApiError('AuthApiError', 'x', status, undefined))).toBe(
      definitive,
    );
  });

  it('never judges a transport failure or an unreadable reply definitive', () => {
    expect(
      isDefinitiveRefusal(new AuthApiError('AuthRetryableFetchError', 'x', 0, undefined)),
    ).toBe(false);
    expect(
      isDefinitiveRefusal(new AuthApiError('AuthUnknownError', 'x', STATUS_BAD_REQUEST, undefined)),
    ).toBe(false);
  });

  it('does not judge an error with no status definitive', () => {
    expect(isDefinitiveRefusal(new AuthApiError('AuthApiError', 'x', undefined, undefined))).toBe(
      false,
    );
  });
});
