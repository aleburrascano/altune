import type { AuthChangeEvent, AuthSource } from '@shared/auth';
import { createAuthClient } from '@shared/auth/adapters/http/client';
import { authPartsHarness } from '@testing/authParts';
import { errorBodyFactory, tokenBodyFactory } from '@testing/factories';
import type { MemoryStorage } from '@testing/memoryStorage';
import { memoryStorage } from '@testing/memoryStorage';
import type { ScriptedFetch, ScriptedReply } from '@testing/scriptedFetch';
import { emptyReply, jsonReply, scriptedFetch, textReply } from '@testing/scriptedFetch';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const ORIGIN = 'https://altune.app';
const SESSION_KEY = 'altune-auth-session-altune';
const SIGNED_OUT_KEY = `${SESSION_KEY}-signed-out`;
const NOW_MS = Date.parse('2026-12-06T12:00:00Z');
const MS_PER_SECOND = 1000;
const ONE_HOUR_S = 3600;
const RENEWAL_MARGIN_S = 90;
const RENEWAL_DELAY_MS = (ONE_HOUR_S - RENEWAL_MARGIN_S) * MS_PER_SECOND;
const RETRY_DELAY_MS = 30_000;
const STATUS_OK = 200;
const TWO_REQUESTS = 2;
const THREE_REQUESTS = 3;
const STATUS_BAD_REQUEST = 400;
const STATUS_UNAUTHORIZED = 401;
const STATUS_NOT_FOUND = 404;
const STATUS_TOO_MANY_REQUESTS = 429;
const STATUS_SERVER_ERROR = 500;
const STATUS_UNAVAILABLE = 503;
const CREDENTIALS = { email: 'ada@example.com', password: 'correct horse' };

interface Harness {
  readonly auth: AuthSource;
  readonly wire: ScriptedFetch;
  readonly storage: MemoryStorage;
}

function pageLoad(replies: readonly ScriptedReply[], storage = memoryStorage()): Harness {
  const wire = scriptedFetch(replies);
  const auth = createAuthClient(
    { origin: ORIGIN },
    { ...authPartsHarness([]).parts, storage, fetch: wire.fetch },
  );
  return { auth, wire, storage };
}

function tokenReply(accessToken: string, expiresInS = ONE_HOUR_S, issuedAtMs = NOW_MS): Response {
  return jsonReply(
    STATUS_OK,
    tokenBodyFactory.build({
      access_token: accessToken,
      expires_in: expiresInS,
      expires_at: issuedAtMs / MS_PER_SECOND + expiresInS,
    }),
  );
}

function refusal(status: number, errorCode: 'refresh_token_not_found' | 'invalid_credentials') {
  return jsonReply(status, errorBodyFactory.build({ code: status, error_code: errorCode }));
}

function failure(status: number): Response {
  return jsonReply(status, errorBodyFactory.build({ code: status }));
}

function recordEvents(auth: AuthSource): AuthChangeEvent[] {
  const events: AuthChangeEvent[] = [];
  auth.onAuthStateChange((event) => events.push(event));
  return events;
}

async function settle(): Promise<void> {
  await vi.advanceTimersByTimeAsync(0);
}

describe('createAuthClient in cookie mode', () => {
  beforeEach(() => {
    vi.useFakeTimers();
    vi.setSystemTime(NOW_MS);
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  describe('signing in', () => {
    it('posts the password grant in cookie mode and keeps the session out of storage', async () => {
      const { auth, wire, storage } = pageLoad([tokenReply('access-1')]);

      const reply = await auth.signInWithPassword(CREDENTIALS);

      expect(wire.requests).toHaveLength(1);
      expect(wire.requests[0]).toEqual({
        url: `${ORIGIN}/auth/v1/token?grant_type=password`,
        method: 'POST',
        headers: {
          'content-type': 'application/json;charset=UTF-8',
          'x-session-mode': 'cookie',
        },
        credentials: 'same-origin',
        body: CREDENTIALS,
      });
      expect(reply).toMatchObject({ ok: true, session: { access_token: 'access-1' } });
      expect(JSON.stringify(storage.entries())).not.toContain('access-1');
    });

    it('never holds a refresh token, even when the server sends one', async () => {
      const { auth, storage } = pageLoad([
        jsonReply(STATUS_OK, tokenBodyFactory.build({ refresh_token: 'refresh-secret' })),
      ]);

      const reply = await auth.signInWithPassword(CREDENTIALS);
      const read = await auth.getSession();

      expect(JSON.stringify([reply, read, storage.entries()])).not.toContain('refresh-secret');
    });

    it('answers a later read from memory without another request', async () => {
      const { auth, wire } = pageLoad([tokenReply('access-1')]);
      await auth.signInWithPassword(CREDENTIALS);

      const read = await auth.getSession();

      expect(read.session?.access_token).toBe('access-1');
      expect(wire.requests).toHaveLength(1);
    });

    it('clears the signed-out mark and the stored session an earlier build left', async () => {
      const storage = memoryStorage({
        [SIGNED_OUT_KEY]: '1',
        [SESSION_KEY]: '{"access_token":"old","refresh_token":"old-refresh"}',
      });
      const { auth } = pageLoad([tokenReply('access-1')], storage);

      await auth.signInWithPassword(CREDENTIALS);

      expect(storage.entries()).toEqual({});
    });

    it.each([
      {
        label: 'a refused password',
        scripted: refusal(STATUS_BAD_REQUEST, 'invalid_credentials'),
        reason: 'invalid_credentials',
      },
      {
        label: 'too many attempts',
        scripted: failure(STATUS_TOO_MANY_REQUESTS),
        reason: 'too_many_attempts',
      },
      { label: 'a server outage', scripted: failure(STATUS_UNAVAILABLE), reason: 'network' },
      { label: 'no network', scripted: new TypeError('Failed to fetch'), reason: 'network' },
      { label: 'an empty reply', scripted: jsonReply(STATUS_OK, {}), reason: 'unknown' },
      {
        label: 'a reply that is not JSON',
        scripted: textReply(STATUS_OK, 'oops'),
        reason: 'unknown',
      },
    ] as const)('reports $label as $reason', async ({ scripted, reason }) => {
      const { auth } = pageLoad([scripted]);

      expect(await auth.signInWithPassword(CREDENTIALS)).toEqual({ ok: false, reason });
    });

    it('leaves nobody signed in after a failed attempt', async () => {
      const { auth, storage } = pageLoad([
        refusal(STATUS_BAD_REQUEST, 'invalid_credentials'),
        refusal(STATUS_BAD_REQUEST, 'refresh_token_not_found'),
      ]);

      await auth.signInWithPassword(CREDENTIALS);
      const read = await auth.getSession();

      expect(read).toEqual({ session: null, error: null });
      expect(storage.entries()).toEqual({ [SIGNED_OUT_KEY]: '1' });
    });
  });

  describe('restoring on load', () => {
    it('makes one refresh with an empty body, shared by every reader', async () => {
      const { auth, wire } = pageLoad([tokenReply('access-1')]);

      const [first, second] = await Promise.all([auth.getSession(), auth.getSession()]);

      expect(wire.requests).toHaveLength(1);
      expect(wire.requests[0]).toMatchObject({
        url: `${ORIGIN}/auth/v1/token?grant_type=refresh_token`,
        method: 'POST',
        credentials: 'same-origin',
        headers: { 'x-session-mode': 'cookie' },
        body: {},
      });
      expect(first.session?.access_token).toBe('access-1');
      expect(second).toEqual(first);
    });

    it('does not mark a restored session as signed out', async () => {
      const { auth, storage } = pageLoad([tokenReply('access-1')]);

      await auth.getSession();

      expect(storage.entries()).toEqual({});
    });

    it('ends signed out and asks nothing on the next load when the cookie is refused', async () => {
      const storage = memoryStorage();
      const firstLoad = pageLoad([refusal(STATUS_BAD_REQUEST, 'refresh_token_not_found')], storage);

      expect(await firstLoad.auth.getSession()).toEqual({ session: null, error: null });
      expect(storage.entries()).toEqual({ [SIGNED_OUT_KEY]: '1' });

      const nextLoad = pageLoad([], storage);
      expect(await nextLoad.auth.getSession()).toEqual({ session: null, error: null });
      expect(nextLoad.wire.requests).toHaveLength(0);
    });

    it.each([[STATUS_SERVER_ERROR], [STATUS_UNAVAILABLE], [STATUS_TOO_MANY_REQUESTS]])(
      'keeps the mark off and tries again in 30 seconds after a %i',
      async (status) => {
        const { auth, wire, storage } = pageLoad([failure(status), tokenReply('access-1')]);

        const read = await auth.getSession();

        expect(read.session).toBeNull();
        expect(read.error?.status).toBe(status);
        expect(storage.entries()).toEqual({});

        await vi.advanceTimersByTimeAsync(RETRY_DELAY_MS - 1);
        expect(wire.requests).toHaveLength(1);
        await vi.advanceTimersByTimeAsync(1);
        expect(wire.requests).toHaveLength(TWO_REQUESTS);
        expect((await auth.getSession()).session?.access_token).toBe('access-1');
        expect(wire.requests).toHaveLength(TWO_REQUESTS);
      },
    );

    it('reports an unreachable server as retryable and keeps the mark off', async () => {
      const { auth, storage } = pageLoad([new TypeError('Failed to fetch')]);

      const read = await auth.getSession();

      expect(read.session).toBeNull();
      expect(read.error?.name).toBe('AuthRetryableFetchError');
      expect(storage.entries()).toEqual({});
    });

    it('treats a reply it cannot read as a failure to retry, not as a sign-out', async () => {
      const { auth, storage } = pageLoad([jsonReply(STATUS_OK, { unexpected: true })]);

      const read = await auth.getSession();

      expect(read.session).toBeNull();
      expect(read.error?.name).toBe('AuthUnknownError');
      expect(storage.entries()).toEqual({});
    });
  });

  describe('keeping the session fresh', () => {
    it('refreshes just before the access token expires and tells listeners', async () => {
      const renewedAtMs = NOW_MS + RENEWAL_DELAY_MS;
      const { auth, wire, storage } = pageLoad([
        refusal(STATUS_BAD_REQUEST, 'refresh_token_not_found'),
        tokenReply('access-1'),
        tokenReply('access-2', ONE_HOUR_S, renewedAtMs),
      ]);
      const events = recordEvents(auth);
      await settle();
      await auth.signInWithPassword(CREDENTIALS);

      await vi.advanceTimersByTimeAsync(RENEWAL_DELAY_MS - 1);
      expect(wire.requests).toHaveLength(TWO_REQUESTS);
      await vi.advanceTimersByTimeAsync(1);

      expect(wire.requests).toHaveLength(THREE_REQUESTS);
      expect(wire.requests[2]).toMatchObject({
        url: `${ORIGIN}/auth/v1/token?grant_type=refresh_token`,
        body: {},
      });
      expect(events).toEqual(['INITIAL_SESSION', 'SIGNED_IN', 'TOKEN_REFRESHED']);
      expect((await auth.getSession()).session?.access_token).toBe('access-2');
      expect(storage.entries()).toEqual({});
    });

    it('refreshes a session that is inside the margin when it is read', async () => {
      const { auth, wire } = pageLoad([
        tokenReply('access-1', RENEWAL_MARGIN_S),
        tokenReply('access-2'),
      ]);
      await auth.signInWithPassword(CREDENTIALS);

      const read = await auth.getSession();

      expect(wire.requests).toHaveLength(TWO_REQUESTS);
      expect(read.session?.access_token).toBe('access-2');
    });

    it('signs the user out when the server refuses a renewal for good', async () => {
      const { auth, storage } = pageLoad([
        tokenReply('access-1', RENEWAL_MARGIN_S),
        refusal(STATUS_UNAUTHORIZED, 'refresh_token_not_found'),
      ]);
      await auth.signInWithPassword(CREDENTIALS);

      const read = await auth.getSession();

      expect(read.session).toBeNull();
      expect(read.error?.status).toBe(STATUS_UNAUTHORIZED);
      expect(storage.entries()).toEqual({ [SIGNED_OUT_KEY]: '1' });
    });

    it('keeps the session and tries again later when a renewal fails in a way that may pass', async () => {
      const { auth, wire } = pageLoad([
        tokenReply('access-1', RENEWAL_MARGIN_S),
        failure(STATUS_UNAVAILABLE),
        tokenReply('access-2'),
      ]);
      await auth.signInWithPassword(CREDENTIALS);

      const failed = await auth.getSession();
      expect(failed.error?.status).toBe(STATUS_UNAVAILABLE);

      await vi.advanceTimersByTimeAsync(RETRY_DELAY_MS);
      expect(wire.requests).toHaveLength(THREE_REQUESTS);
      expect((await auth.getSession()).session?.access_token).toBe('access-2');
    });
  });

  describe('signing out', () => {
    async function signedInPage(logout: ScriptedReply): Promise<Harness> {
      const page = pageLoad([tokenReply('access-1'), logout]);
      await page.auth.signInWithPassword(CREDENTIALS);
      return page;
    }

    it('revokes the session with the bearer token, then forgets it and sets the mark', async () => {
      const { auth, wire, storage } = await signedInPage(emptyReply());

      const reply = await auth.signOut();

      expect(reply).toEqual({ error: null });
      expect(wire.requests[1]).toMatchObject({
        url: `${ORIGIN}/auth/v1/logout?scope=global`,
        method: 'POST',
        credentials: 'same-origin',
        headers: { authorization: 'Bearer access-1', 'x-session-mode': 'cookie' },
      });
      expect(storage.entries()).toEqual({ [SIGNED_OUT_KEY]: '1' });
      expect(await auth.getSession()).toEqual({ session: null, error: null });
      expect(wire.requests).toHaveLength(TWO_REQUESTS);
    });

    it('removes a PKCE verifier left by a sign-in that was never finished', async () => {
      const { auth, storage } = await signedInPage(emptyReply());
      await storage.setItem(`${SESSION_KEY}-code-verifier`, 'left-over');

      await auth.signOut();

      expect(storage.entries()).toEqual({ [SIGNED_OUT_KEY]: '1' });
    });

    it('tells listeners the session ended', async () => {
      const { auth } = await signedInPage(emptyReply());
      const events = recordEvents(auth);
      await settle();

      await auth.signOut();

      expect(events).toEqual(['INITIAL_SESSION', 'SIGNED_OUT']);
    });

    it.each([[STATUS_UNAUTHORIZED], [STATUS_NOT_FOUND]])(
      'still signs out here when the server says the session is already gone (%i)',
      async (status) => {
        const { auth, storage } = await signedInPage(failure(status));

        expect(await auth.signOut()).toEqual({ error: null });
        expect(storage.entries()).toEqual({ [SIGNED_OUT_KEY]: '1' });
      },
    );

    it('keeps the session and reports the error when the server fails, so the user can retry', async () => {
      const { auth, wire, storage } = await signedInPage(failure(STATUS_SERVER_ERROR));

      const reply = await auth.signOut();

      expect(reply.error?.status).toBe(STATUS_SERVER_ERROR);
      expect(storage.entries()).toEqual({});
      expect((await auth.getSession()).session?.access_token).toBe('access-1');
      expect(wire.requests).toHaveLength(TWO_REQUESTS);
    });

    it('keeps the session and reports the error when the server cannot be reached', async () => {
      const { auth } = await signedInPage(new TypeError('Failed to fetch'));

      const reply = await auth.signOut();

      expect(reply.error?.name).toBe('AuthRetryableFetchError');
      expect((await auth.getSession()).session?.access_token).toBe('access-1');
    });

    it('sends no logout when nobody is signed in, and ends cleanly', async () => {
      const { auth, wire } = pageLoad([], memoryStorage({ [SIGNED_OUT_KEY]: '1' }));

      expect(await auth.signOut()).toEqual({ error: null });
      expect(wire.requests).toHaveLength(0);
    });

    it('stops renewing once signed out', async () => {
      const { auth, wire } = await signedInPage(emptyReply());
      await auth.signOut();
      expect(vi.getTimerCount()).toBe(0);

      await vi.advanceTimersByTimeAsync(ONE_HOUR_S * MS_PER_SECOND);

      expect(wire.requests).toHaveLength(TWO_REQUESTS);
    });
  });

  describe('listeners', () => {
    it('stops telling a listener that unsubscribed', async () => {
      const { auth } = pageLoad([
        refusal(STATUS_BAD_REQUEST, 'refresh_token_not_found'),
        tokenReply('access-1'),
      ]);
      const events: AuthChangeEvent[] = [];
      const unsubscribe = auth.onAuthStateChange((event) => events.push(event));
      await settle();

      unsubscribe();
      await auth.signInWithPassword(CREDENTIALS);

      expect(events).toEqual(['INITIAL_SESSION']);
    });

    it('keeps telling the others when one listener throws', async () => {
      const { auth } = pageLoad([
        refusal(STATUS_BAD_REQUEST, 'refresh_token_not_found'),
        tokenReply('access-1'),
      ]);
      auth.onAuthStateChange(() => {
        throw new Error('listener bug');
      });
      const events = recordEvents(auth);
      await settle();

      await auth.signInWithPassword(CREDENTIALS);

      expect(events).toContain('SIGNED_IN');
    });
  });
});
