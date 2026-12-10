import { createAuthClient } from '@shared/auth';
import { flushPromises } from '@testing/flushPromises';
import { wallNow } from '@shared/timing';
import { parseJson } from '@testing/typedDoubles';

const { fakeFetch, __http } = require('@testing/doubles/fetch.js');

const FIXTURE = { url: 'https://fixture.altune.test' };
const PAGE_ORIGIN = 'https://page.altune.test';
const SESSION_KEY = 'altune-auth-session-fixture';
const HOUR_S = 3600;
const MS_PER_SECOND = 1000;
const REFUSED = 400;
const SIGN_IN_THEN_LOGOUT = 2;

interface Call {
  url: string;
  init: RequestInit | undefined;
}

function replyBody(userId: string, withRefreshToken: boolean) {
  return {
    access_token: `access-${userId}`,
    refresh_token: withRefreshToken ? `refresh-${userId}` : undefined,
    expires_in: HOUR_S,
    expires_at: Math.floor(wallNow() / MS_PER_SECOND) + HOUR_S,
    token_type: 'bearer',
    user: { id: userId, email: `${userId}@altune.test` },
  };
}

function webClient(
  held: Record<string, string> = {},
  items: Map<string, string> = new Map<string, string>(Object.entries(held)),
) {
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
  it('keeps nothing in web storage after sign-in, even when the reply carries a refresh token', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u1', true) });
    const { auth, items, calls } = webClient();

    const { data, error } = await auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    expect(error).toBeNull();
    expect(data.session?.access_token).toBe('access-u1');
    expect(data.session?.refresh_token).toBeUndefined();
    expect(items.size).toBe(0);
    const held = await auth.getSession();
    expect(held.data.session?.access_token).toBe('access-u1');
    expect(calls).toHaveLength(1);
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

  it('restores the session on page load with one refresh that has an empty body and the cookie', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u2', false) });
    const { auth, items, calls } = webClient();

    const [first, second] = await Promise.all([auth.getSession(), auth.getSession()]);
    await auth.getSession();

    expect(first.data.session?.access_token).toBe('access-u2');
    expect(second.data.session?.access_token).toBe('access-u2');
    expect(calls).toHaveLength(1);
    expect(calls[0]?.url).toBe(`${PAGE_ORIGIN}/auth/v1/token?grant_type=refresh_token`);
    expect(calls[0]?.init?.credentials).toBe('same-origin');
    expect(sentBody(calls[0])).toEqual({});
    expect(items.size).toBe(0);
  });

  it('says it is renewing from the moment the restoring refresh is sent until its reply lands', async () => {
    const release = __http.hold('POST /auth/v1/token', {
      status: 200,
      json: replyBody('u2', false),
    });
    const client = webClient();
    const before = client.isRenewing();

    const restoring = client.auth.getSession();
    await flushPromises();
    const during = client.isRenewing();
    release();
    await restoring;

    expect([before, during, client.isRenewing()]).toEqual([false, true, false]);
  });

  it('reports a visitor with no cookie as signed out, without an error', async () => {
    __http.reply('POST /auth/v1/token', {
      status: REFUSED,
      json: { code: REFUSED, error_code: 'refresh_token_not_found', msg: 'gone' },
    });
    const { auth } = webClient();
    const events: string[] = [];
    auth.onAuthStateChange((event) => events.push(event));

    const { data, error } = await auth.getSession();
    await flushPromises();

    expect(data.session).toBeNull();
    expect(error).toBeNull();
    expect(events).not.toContain('SIGNED_OUT');
  });

  it('reports a server that is down as an error and keeps trying, not as signed out', async () => {
    __http.reply('POST /auth/v1/token', { status: 503, json: {} });
    const { auth } = webClient();

    const { data, error } = await auth.getSession();

    expect(data.session).toBeNull();
    expect(error).not.toBeNull();
  });

  it('stays signed out after a sign-out whose request failed, though the cookie would still refresh', async () => {
    __http.replyOnce('POST /auth/v1/token', { status: 200, json: replyBody('u1', false) });
    __http.reply('POST /auth/v1/logout', { status: 503, json: {} });
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u2', false) });
    const items = new Map<string, string>();
    const { auth, clearPersistedSession, calls } = webClient({}, items);
    await auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    const refused = await auth.signOut();
    await clearPersistedSession();
    await auth.signOut({ scope: 'local' });
    const { data } = await auth.getSession();

    expect(refused.error).not.toBeNull();
    expect(data.session).toBeNull();
    expect(calls).toHaveLength(SIGN_IN_THEN_LOGOUT);
    const afterReload = webClient({}, items);
    expect((await afterReload.auth.getSession()).data.session).toBeNull();
    expect(afterReload.calls).toHaveLength(0);
  });

  it('signs out another open tab too, and never renews it from the cookie that survived', async () => {
    __http.replyOnce('POST /auth/v1/token', { status: 200, json: replyBody('u1', false) });
    __http.replyOnce('POST /auth/v1/token', { status: 200, json: replyBody('u2', false) });
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u9', false) });
    __http.reply('POST /auth/v1/logout', { status: 503, json: {} });
    const items = new Map<string, string>();
    const tabA = webClient({}, items);
    await tabA.auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });
    const tabB = webClient({}, items);
    expect((await tabB.auth.getSession()).data.session?.access_token).toBe('access-u2');

    await tabA.auth.signOut();
    await tabA.clearPersistedSession();
    await tabA.auth.signOut({ scope: 'local' });
    const { data } = await tabB.auth.getSession();

    expect(data.session).toBeNull();
    expect(tabB.calls).toHaveLength(1);
    const reloaded = webClient({}, items);
    expect((await reloaded.auth.getSession()).data.session).toBeNull();
    expect(reloaded.calls).toHaveLength(0);
  });

  it('restores again after the next sign-in clears the signed-out mark', async () => {
    __http.replyOnce('POST /auth/v1/token', { status: 200, json: replyBody('u1', false) });
    __http.replyOnce('POST /auth/v1/token', { status: 200, json: replyBody('u3', false) });
    __http.reply('POST /auth/v1/token', { status: 200, json: replyBody('u4', false) });
    const items = new Map<string, string>();
    const first = webClient({}, items);
    await first.auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });
    await first.clearPersistedSession();
    await first.auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    const afterReload = webClient({}, items);
    const { data } = await afterReload.auth.getSession();

    expect(data.session?.access_token).toBe('access-u4');
  });

  it('does not ask the server again after it refused a visitor who has no cookie', async () => {
    __http.reply('POST /auth/v1/token', {
      status: REFUSED,
      json: { code: REFUSED, error_code: 'refresh_token_not_found', msg: 'gone' },
    });
    const { auth, calls } = webClient();

    await auth.getSession();
    await auth.getSession();

    expect(calls).toHaveLength(1);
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
    expect(items.size).toBe(0);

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
    expect(items.has(SESSION_KEY)).toBe(true);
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
