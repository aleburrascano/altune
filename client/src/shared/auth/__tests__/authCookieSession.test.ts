import { createAuthClient } from '@shared/auth';
import { wallNow } from '@shared/timing';
import { parseJson } from '@testing/typedDoubles';

const { fakeFetch, __http } = require('@testing/doubles/fetch.js');

const FIXTURE = { url: 'https://fixture.altune.test' };
const PAGE_ORIGIN = 'https://page.altune.test';
const SESSION_KEY = 'altune-auth-session-fixture';
const HOUR_S = 3600;
const MS_PER_SECOND = 1000;
const REFUSED = 400;

interface Call {
  url: string;
  init: RequestInit | undefined;
}

function replyBody(userId: string, withRefreshToken: boolean) {
  return {
    access_token: `access-${userId}`,
    ...(withRefreshToken ? { refresh_token: `refresh-${userId}` } : {}),
    expires_in: HOUR_S,
    expires_at: Math.floor(wallNow() / MS_PER_SECOND) + HOUR_S,
    token_type: 'bearer',
    user: { id: userId, email: `${userId}@altune.test` },
  };
}

function webClient(held: Record<string, string> = {}) {
  const items = new Map<string, string>(Object.entries(held));
  const calls: Call[] = [];
  const client = createAuthClient(FIXTURE, {
    storage: {
      getItem: (key) => Promise.resolve(items.get(key) ?? null),
      setItem: (key, value) => Promise.resolve(void items.set(key, value)),
      removeItem: (key) => Promise.resolve(void items.delete(key)),
    },
    fetch: (url, init) => {
      calls.push({ url: String(url), init });
      return fakeFetch(url, init);
    },
    navigate: () => undefined,
    cookieOrigin: PAGE_ORIGIN,
  });
  return { ...client, items, calls };
}

function storedText(items: Map<string, string>): string {
  return items.get(SESSION_KEY) ?? '';
}

function sentBody(call: Call | undefined): Record<string, unknown> {
  return parseJson<Record<string, unknown>>(String(call?.init?.body));
}

describe('a web session that keeps its refresh token in a cookie', () => {
  it('stores no refresh token after sign-in, even when the reply carries one', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u1', true) });
    const { auth, items } = webClient();

    const { data, error } = await auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    expect(error).toBeNull();
    expect(data.session?.access_token).toBe('access-u1');
    expect(data.session?.refresh_token).toBeUndefined();
    expect(storedText(items)).toContain('access-u1');
    expect(storedText(items)).not.toContain('refresh');
  });

  it('accepts a reply with no refresh token, which is what the server sends the web', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u1', false) });
    const { auth } = webClient();

    const { data, error } = await auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    expect(error).toBeNull();
    expect(data.session?.user.id).toBe('u1');
  });

  it('sends every request to the page origin with credentials and the session-mode header', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u1', false) });
    const { auth, calls } = webClient();

    await auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    expect(calls[0]?.url).toBe(`${PAGE_ORIGIN}/auth/v1/token?grant_type=password`);
    expect(calls[0]?.init?.credentials).toBe('same-origin');
    expect(calls[0]?.init?.headers).toMatchObject({ 'X-Session-Mode': 'cookie' });
  });

  it('refreshes an expired session with an empty body and the cookie, and stores no token', async () => {
    const expired = { ...replyBody('u1', false), expires_at: 1 };
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u2', false) });
    const { auth, items, calls } = webClient({ [SESSION_KEY]: JSON.stringify(expired) });

    const { data } = await auth.getSession();

    expect(data.session?.access_token).toBe('access-u2');
    expect(calls[0]?.url).toBe(`${PAGE_ORIGIN}/auth/v1/token?grant_type=refresh_token`);
    expect(calls[0]?.init?.credentials).toBe('same-origin');
    expect(sentBody(calls[0])).toEqual({});
    expect(storedText(items)).not.toContain('refresh');
  });

  it('moves a refresh token stored before the cookie flow: sends it once, then deletes it from storage', async () => {
    const legacy = replyBody('u1', true);
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u1', false) });
    const { auth, items, calls } = webClient({ [SESSION_KEY]: JSON.stringify(legacy) });

    const first = await auth.getSession();

    expect(first.error).toBeNull();
    expect(first.data.session?.user.id).toBe('u1');
    expect(calls).toHaveLength(1);
    expect(sentBody(calls[0])).toEqual({ refresh_token: 'refresh-u1' });
    expect(storedText(items)).not.toContain('refresh');

    await auth.getSession();
    expect(calls).toHaveLength(1);
  });

  it('keeps the signed-in session when the one-time move fails for a moment, and keeps the token to try again', async () => {
    const legacy = replyBody('u1', true);
    __http.reply('POST /auth/v1/token', { status: 503, json: {} });
    const { auth, items } = webClient({ [SESSION_KEY]: JSON.stringify(legacy) });

    const { data, error } = await auth.getSession();

    expect(error).toBeNull();
    expect(data.session?.user.id).toBe('u1');
    expect(storedText(items)).toContain('refresh-u1');
  });

  it('signs the person out when the server refuses the moved token for good', async () => {
    const legacy = replyBody('u1', true);
    __http.reply('POST /auth/v1/token', {
      status: REFUSED,
      json: { code: REFUSED, error_code: 'refresh_token_not_found', msg: 'gone' },
    });
    const { auth, items } = webClient({ [SESSION_KEY]: JSON.stringify(legacy) });

    const { data } = await auth.getSession();

    expect(data.session).toBeNull();
    expect(items.has(SESSION_KEY)).toBe(false);
  });
});

describe('a native session', () => {
  it('still sends the refresh token in the body, keeps it, and adds no cookie header', async () => {
    const items = new Map<string, string>();
    const calls: Call[] = [];
    const native = createAuthClient(FIXTURE, {
      storage: {
        getItem: (key) => Promise.resolve(items.get(key) ?? null),
        setItem: (key, value) => Promise.resolve(void items.set(key, value)),
        removeItem: (key) => Promise.resolve(void items.delete(key)),
      },
      fetch: (url, init) => {
        calls.push({ url: String(url), init });
        return fakeFetch(url, init);
      },
      navigate: () => undefined,
    });
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u1', true) });

    await native.auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    expect(storedText(items)).toContain('refresh-u1');
    expect(calls[0]?.url).toBe(`${FIXTURE.url}/auth/v1/token?grant_type=password`);
    expect(calls[0]?.init?.credentials).toBeUndefined();
    expect(calls[0]?.init?.headers).not.toHaveProperty('X-Session-Mode');
  });
});
