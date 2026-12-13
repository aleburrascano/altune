import type { AuthChangeEvent, AuthSource } from '@shared/auth';
import { createAuthClient } from '@shared/auth/adapters/http/client';
import type { AuthPartsHarness } from '@testing/authParts';
import { authPartsHarness, FIXED_PKCE } from '@testing/authParts';
import {
  errorBodyFactory,
  identityBodyFactory,
  tokenBodyFactory,
  userBodyFactory,
} from '@testing/factories';
import type { ScriptedFetch, ScriptedReply } from '@testing/scriptedFetch';
import { emptyReply, jsonReply, textReply } from '@testing/scriptedFetch';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const ORIGIN = 'https://altune.app';
const VERIFIER_KEY = 'altune-auth-session-altune-code-verifier';
const STATUS_OK = 200;
const STATUS_BAD_REQUEST = 400;
const STATUS_UNPROCESSABLE = 422;
const STATUS_TOO_MANY_REQUESTS = 429;
const STATUS_SERVER_ERROR = 500;
const CREDENTIALS = { email: 'ada@example.com', password: 'Correct-horse-1' };

interface Harness extends AuthPartsHarness {
  readonly auth: AuthSource;
  readonly events: AuthChangeEvent[];
}

function pageLoad(replies: readonly ScriptedReply[]): Harness {
  const harness = authPartsHarness([
    jsonReply(
      STATUS_BAD_REQUEST,
      errorBodyFactory.build({ code: STATUS_BAD_REQUEST, error_code: 'refresh_token_not_found' }),
    ),
    ...replies,
  ]);
  const auth = createAuthClient({ origin: ORIGIN }, harness.parts);
  const events: AuthChangeEvent[] = [];
  auth.onAuthStateChange((event) => events.push(event));
  const wire: ScriptedFetch = {
    fetch: harness.wire.fetch,
    get requests() {
      return harness.wire.requests.slice(1);
    },
  };
  return { ...harness, wire, auth, events };
}

function failure(status: number, errorCode: 'weak_password' | 'signup_disabled' | 'other') {
  return jsonReply(
    status,
    errorBodyFactory.build({
      code: status,
      error_code: errorCode === 'other' ? 'unexpected_failure' : errorCode,
    }),
  );
}

function tokenReply(accessToken: string): Response {
  return jsonReply(STATUS_OK, tokenBodyFactory.build({ access_token: accessToken }));
}

function signedUpUser(identities: number): Response {
  return jsonReply(
    STATUS_OK,
    userBodyFactory.build({ identities: identityBodyFactory.buildList(identities) }),
  );
}

describe('the account calls of createAuthClient', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  describe('signUp', () => {
    it('posts the credentials with the confirm landing and a PKCE challenge, in cookie mode', async () => {
      const { auth, wire, storage } = pageLoad([signedUpUser(1)]);

      const reply = await auth.signUp(CREDENTIALS);

      expect(reply).toEqual({ ok: true, outcome: 'awaiting-confirmation' });
      expect(wire.requests[0]).toMatchObject({
        url: `${ORIGIN}/auth/v1/signup?redirect_to=${encodeURIComponent(`${ORIGIN}/auth/confirm`)}`,
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'x-session-mode': 'cookie' },
        body: {
          ...CREDENTIALS,
          code_challenge: FIXED_PKCE.challenge,
          code_challenge_method: 'S256',
        },
      });
      expect(storage.entries()[VERIFIER_KEY]).toBe(FIXED_PKCE.verifier);
    });

    it('signs the person in when the server answers with a session', async () => {
      const { auth, events } = pageLoad([tokenReply('access-1')]);

      const reply = await auth.signUp(CREDENTIALS);
      const read = await auth.getSession();

      expect(reply).toEqual({ ok: true, outcome: 'signed-in' });
      expect(read.session?.access_token).toBe('access-1');
      expect(events).toContain('SIGNED_IN');
    });

    it('reads a user with no identities as an address that is already taken', async () => {
      const { auth } = pageLoad([signedUpUser(0)]);

      expect(await auth.signUp(CREDENTIALS)).toEqual({ ok: false, reason: 'already_registered' });
    });

    it.each([
      {
        label: 'a weak password',
        scripted: failure(STATUS_UNPROCESSABLE, 'weak_password'),
        reason: 'weak_password',
      },
      {
        label: 'closed sign-ups',
        scripted: failure(STATUS_BAD_REQUEST, 'signup_disabled'),
        reason: 'signup_disabled',
      },
      {
        label: 'too many requests',
        scripted: failure(STATUS_TOO_MANY_REQUESTS, 'other'),
        reason: 'too_many_attempts',
      },
      {
        label: 'a server outage',
        scripted: failure(STATUS_SERVER_ERROR, 'other'),
        reason: 'network',
      },
      { label: 'no network', scripted: new TypeError('Failed to fetch'), reason: 'network' },
      {
        label: 'a reply that is not JSON',
        scripted: textReply(STATUS_OK, 'oops'),
        reason: 'unknown',
      },
      {
        label: 'a user with no identity list',
        scripted: jsonReply(STATUS_OK, {}),
        reason: 'unknown',
      },
    ] as const)('reports $label as $reason', async ({ scripted, reason }) => {
      const { auth } = pageLoad([scripted]);

      expect(await auth.signUp(CREDENTIALS)).toEqual({ ok: false, reason });
    });
  });

  describe('requestPasswordReset', () => {
    it('posts the email with the recovery landing and a PKCE challenge', async () => {
      const { auth, wire } = pageLoad([jsonReply(STATUS_OK, {})]);

      const reply = await auth.requestPasswordReset('ada@example.com');

      expect(reply).toEqual({ ok: true });
      expect(wire.requests[0]).toMatchObject({
        url: `${ORIGIN}/auth/v1/recover?redirect_to=${encodeURIComponent(`${ORIGIN}/auth/recovery`)}`,
        method: 'POST',
        body: {
          email: 'ada@example.com',
          code_challenge: FIXED_PKCE.challenge,
          code_challenge_method: 'S256',
        },
      });
    });

    it.each([
      {
        label: 'too many requests',
        scripted: failure(STATUS_TOO_MANY_REQUESTS, 'other'),
        reason: 'too_many_attempts',
      },
      {
        label: 'a server outage',
        scripted: failure(STATUS_SERVER_ERROR, 'other'),
        reason: 'network',
      },
      { label: 'no network', scripted: new TypeError('Failed to fetch'), reason: 'network' },
      {
        label: 'a refusal it does not know',
        scripted: failure(STATUS_BAD_REQUEST, 'other'),
        reason: 'unknown',
      },
    ] as const)('reports $label as $reason', async ({ scripted, reason }) => {
      const { auth } = pageLoad([scripted]);

      expect(await auth.requestPasswordReset('ada@example.com')).toEqual({ ok: false, reason });
    });
  });

  describe('updatePassword', () => {
    it('puts the new password with the bearer token of the held session', async () => {
      const { auth, wire } = pageLoad([tokenReply('access-1'), jsonReply(STATUS_OK, {})]);
      await auth.signInWithPassword(CREDENTIALS);

      const reply = await auth.updatePassword('New-password-2');

      expect(reply).toEqual({ ok: true });
      expect(wire.requests[1]).toMatchObject({
        url: `${ORIGIN}/auth/v1/user`,
        method: 'PUT',
        headers: { authorization: 'Bearer access-1' },
        body: { password: 'New-password-2' },
      });
    });

    it('says unknown, and sends nothing, when nobody is signed in', async () => {
      const { auth, wire } = pageLoad([]);

      const reply = await auth.updatePassword('New-password-2');

      expect(reply).toEqual({ ok: false, reason: 'unknown' });
      expect(wire.requests.map((request) => request.url)).not.toContain(`${ORIGIN}/auth/v1/user`);
    });

    it.each([
      {
        label: 'a weak password',
        scripted: failure(STATUS_UNPROCESSABLE, 'weak_password'),
        reason: 'weak_password',
      },
      {
        label: 'too many requests',
        scripted: failure(STATUS_TOO_MANY_REQUESTS, 'other'),
        reason: 'too_many_attempts',
      },
      { label: 'no network', scripted: new TypeError('Failed to fetch'), reason: 'network' },
    ] as const)('reports $label as $reason', async ({ scripted, reason }) => {
      const { auth } = pageLoad([tokenReply('access-1'), scripted]);
      await auth.signInWithPassword(CREDENTIALS);

      expect(await auth.updatePassword('New-password-2')).toEqual({ ok: false, reason });
    });
  });

  describe('signOutOtherSessions', () => {
    it('asks the server to end the other sessions and keeps this one', async () => {
      const { auth, wire, events } = pageLoad([tokenReply('access-1'), emptyReply()]);
      await auth.signInWithPassword(CREDENTIALS);

      const reply = await auth.signOutOtherSessions();

      expect(reply).toEqual({ error: null });
      expect(wire.requests[1]?.url).toBe(`${ORIGIN}/auth/v1/logout?scope=others`);
      expect(events).not.toContain('SIGNED_OUT');
      expect((await auth.getSession()).session?.access_token).toBe('access-1');
    });

    it('returns the error when the server refuses', async () => {
      const { auth } = pageLoad([tokenReply('access-1'), failure(STATUS_SERVER_ERROR, 'other')]);
      await auth.signInWithPassword(CREDENTIALS);

      expect((await auth.signOutOtherSessions()).error).not.toBeNull();
    });
  });

  describe('startOAuth', () => {
    it('keeps the verifier in storage and sends the browser to the authorize route', async () => {
      const { auth, storage, navigations, wire } = pageLoad([]);

      const reply = await auth.startOAuth('google');

      expect(reply).toEqual({ ok: true });
      expect(wire.requests).toHaveLength(0);
      expect(storage.entries()[VERIFIER_KEY]).toBe(FIXED_PKCE.verifier);
      const target = new URL(navigations[0] ?? '');
      expect(`${target.origin}${target.pathname}`).toBe(`${ORIGIN}/auth/v1/authorize`);
      expect(Object.fromEntries(target.searchParams)).toEqual({
        provider: 'google',
        redirect_to: `${ORIGIN}/auth/callback`,
        code_challenge: FIXED_PKCE.challenge,
        code_challenge_method: 'S256',
      });
    });
  });

  describe('exchangeCode', () => {
    it('posts the code with the stored verifier, signs in and spends the verifier', async () => {
      const { auth, wire, storage, events } = pageLoad([
        jsonReply(STATUS_OK, {}),
        tokenReply('access-2'),
      ]);
      await auth.requestPasswordReset('ada@example.com');

      const reply = await auth.exchangeCode('code-1');

      expect(reply).toMatchObject({ ok: true, session: { access_token: 'access-2' } });
      expect(wire.requests[1]).toMatchObject({
        url: `${ORIGIN}/auth/v1/token?grant_type=pkce`,
        body: { auth_code: 'code-1', code_verifier: FIXED_PKCE.verifier },
      });
      expect(storage.entries()[VERIFIER_KEY]).toBeUndefined();
      expect(events).toContain('SIGNED_IN');
    });

    it('answers unknown without asking the server when no sign-in was started here', async () => {
      const { auth, wire } = pageLoad([]);

      expect(await auth.exchangeCode('code-1')).toEqual({ ok: false, reason: 'unknown' });
      expect(wire.requests).toHaveLength(0);
    });

    it('spends the verifier when the server refuses the code, so the same code is not tried twice', async () => {
      const { auth, storage } = pageLoad([
        jsonReply(STATUS_OK, {}),
        failure(STATUS_BAD_REQUEST, 'other'),
      ]);
      await auth.requestPasswordReset('ada@example.com');

      expect(await auth.exchangeCode('code-1')).toEqual({ ok: false, reason: 'unknown' });
      expect(storage.entries()[VERIFIER_KEY]).toBeUndefined();
    });

    it('keeps the verifier when the network failed, so the link can be tried again', async () => {
      const { auth, storage } = pageLoad([
        jsonReply(STATUS_OK, {}),
        new TypeError('Failed to fetch'),
      ]);
      await auth.requestPasswordReset('ada@example.com');

      expect(await auth.exchangeCode('code-1')).toEqual({ ok: false, reason: 'network' });
      expect(storage.entries()[VERIFIER_KEY]).toBe(FIXED_PKCE.verifier);
    });

    it('reads a verifier an older build stored with a mark after a slash', async () => {
      const { auth, wire, storage } = pageLoad([tokenReply('access-2')]);
      await storage.setItem(VERIFIER_KEY, `${FIXED_PKCE.verifier}/PASSWORD_RECOVERY`);

      await auth.exchangeCode('code-1');

      expect(wire.requests[0]?.body).toMatchObject({ code_verifier: FIXED_PKCE.verifier });
    });
  });

  describe('verifyLink', () => {
    it('posts the type and token hash and signs the person in', async () => {
      const { auth, wire, events } = pageLoad([tokenReply('access-3')]);
      await auth.getSession();

      const reply = await auth.verifyLink({ type: 'recovery', tokenHash: 'hash-1' });

      expect(reply).toMatchObject({ ok: true, session: { access_token: 'access-3' } });
      expect(wire.requests[0]).toMatchObject({
        url: `${ORIGIN}/auth/v1/verify`,
        method: 'POST',
        body: { type: 'recovery', token_hash: 'hash-1' },
      });
      expect(events).toContain('SIGNED_IN');
    });

    it.each([
      { label: 'a spent link', scripted: failure(STATUS_BAD_REQUEST, 'other'), reason: 'unknown' },
      {
        label: 'too many requests',
        scripted: failure(STATUS_TOO_MANY_REQUESTS, 'other'),
        reason: 'too_many_attempts',
      },
      {
        label: 'a server outage',
        scripted: failure(STATUS_SERVER_ERROR, 'other'),
        reason: 'network',
      },
      { label: 'no network', scripted: new TypeError('Failed to fetch'), reason: 'network' },
      { label: 'a reply with no session', scripted: jsonReply(STATUS_OK, {}), reason: 'unknown' },
    ] as const)('reports $label as $reason and signs nobody in', async ({ scripted, reason }) => {
      const { auth, events } = pageLoad([scripted]);
      await auth.getSession();

      expect(await auth.verifyLink({ type: 'signup', tokenHash: 'hash-1' })).toEqual({
        ok: false,
        reason,
      });
      expect(events).not.toContain('SIGNED_IN');
    });
  });

  describe('weak passwords the server explains', () => {
    const REASONS = ['length', 'characters'];

    function weakRefusal(): Response {
      return jsonReply(
        STATUS_UNPROCESSABLE,
        errorBodyFactory.build({
          code: STATUS_UNPROCESSABLE,
          error_code: 'weak_password',
          weak_password: { reasons: REASONS },
        }),
      );
    }

    it('hands the reasons of a refused sign-up to the caller', async () => {
      const { auth } = pageLoad([weakRefusal()]);

      expect(await auth.signUp(CREDENTIALS)).toEqual({
        ok: false,
        reason: 'weak_password',
        weakReasons: REASONS,
      });
    });

    it('hands the reasons of a refused password change to the caller', async () => {
      const { auth } = pageLoad([tokenReply('access-1'), weakRefusal()]);
      await auth.signInWithPassword(CREDENTIALS);

      expect(await auth.updatePassword('New-password-2')).toEqual({
        ok: false,
        reason: 'weak_password',
        weakReasons: REASONS,
      });
    });

    it('flags a sign-in whose password the server calls weak, and still signs in', async () => {
      const { auth, events } = pageLoad([
        jsonReply(
          STATUS_OK,
          tokenBodyFactory.build({ access_token: 'access-1', weak_password: { reasons: REASONS } }),
        ),
      ]);

      await auth.getSession();
      const reply = await auth.signInWithPassword(CREDENTIALS);

      expect(reply).toMatchObject({ ok: true, weakPassword: true });
      expect(events).toContain('SIGNED_IN');
    });

    it('does not flag a sign-in with a strong password', async () => {
      const { auth } = pageLoad([tokenReply('access-1')]);
      await auth.getSession();

      expect(await auth.signInWithPassword(CREDENTIALS)).toMatchObject({
        ok: true,
        weakPassword: false,
      });
    });
  });
});
