import { createAuthClient } from '@shared/auth';
import { flushPromises } from '@testing/flushPromises';
import { parseJson, presentOrFail, recordedRequests } from '@testing/typedDoubles';
import { wallNow } from '@shared/timing';

const { fakeFetch, __http } = require('@testing/doubles/fetch.js');

const FIXTURE = { url: 'https://fixture.altune.test' };
const SESSION_KEY = 'altune-auth-session-fixture';
const VERIFIER_KEY = `${SESSION_KEY}-code-verifier`;
const HOUR_S = 3600;
const MS_PER_SECOND = 1000;
const REFUSED = 400;
const UNAUTHORIZED = 401;
const FORBIDDEN = 403;
const NOT_FOUND = 404;
const RATE_LIMITED = 429;
const EXPIRING_S = 30;
const RETRY_AFTER_MS = 30_000;
const FAILED_THEN_RETRIED = 2;
const UNAVAILABLE = 503;
const SERVER_ERROR = 500;

interface Event {
  event: string;
  userId: string | null;
}

function sessionJson(userId: string, lifetimeS = HOUR_S) {
  return {
    access_token: `access-${userId}`,
    refresh_token: `refresh-${userId}`,
    expires_in: lifetimeS,
    expires_at: Math.floor(wallNow() / MS_PER_SECOND) + lifetimeS,
    token_type: 'bearer',
    user: { id: userId, email: `${userId}@altune.test` },
  };
}

function newClient(held: Record<string, string> = {}) {
  const items = new Map<string, string>(Object.entries(held));
  const navigated: string[] = [];
  const client = createAuthClient(FIXTURE, {
    storage: {
      getItem: (key) => Promise.resolve(items.get(key) ?? null),
      setItem: (key, value) => Promise.resolve(void items.set(key, value)),
      removeItem: (key) => Promise.resolve(void items.delete(key)),
    },
    fetch: fakeFetch,
    navigate: (url) => navigated.push(url),
  });
  const events: Event[] = [];
  client.auth.onAuthStateChange((event, session) =>
    events.push({ event, userId: session?.user.id ?? null }),
  );
  return { ...client, items, navigated, events };
}

function seed(items: Map<string, string>, userId: string, lifetimeS = HOUR_S): void {
  items.set(SESSION_KEY, JSON.stringify(sessionJson(userId, lifetimeS)));
}

function lastBody(): Record<string, unknown> {
  return parseJson<Record<string, unknown>>(__http.last().body);
}

function eventNames(events: Event[]): string[] {
  return events.map(({ event }) => event);
}

afterEach(() => {
  jest.useRealTimers();
});

describe('signInWithPassword', () => {
  it('posts the credentials, returns the session, stores it and announces SIGNED_IN', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, json: sessionJson('u1') });
    const { auth, items, events } = newClient();

    const { data, error } = await auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    expect(error).toBeNull();
    expect(data.session?.access_token).toBe('access-u1');
    expect(__http.last().query).toBe('grant_type=password');
    expect(lastBody()).toEqual({ email: 'a@b.co', password: 'pw' });
    expect(items.has(SESSION_KEY)).toBe(true);
    await flushPromises();
    expect(events).toContainEqual({ event: 'SIGNED_IN', userId: 'u1' });
  });

  it('names a refused password by its code and status, and stores nothing', async () => {
    __http.reply('POST /auth/v1/token', {
      status: REFUSED,
      json: { code: REFUSED, error_code: 'invalid_credentials', msg: 'Invalid login credentials' },
    });
    const { auth, items } = newClient();

    const { data, error } = await auth.signInWithPassword({ email: 'a@b.co', password: 'bad' });

    expect(data.session).toBeNull();
    expect(error).toMatchObject({
      name: 'AuthApiError',
      code: 'invalid_credentials',
      status: REFUSED,
      message: 'Invalid login credentials',
    });
    expect(items.size).toBe(0);
  });

  it('reports an unreachable server as a retryable fetch error with status 0', async () => {
    __http.fail('POST /auth/v1/token');
    const { auth } = newClient();

    const { error } = await auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    expect(error).toMatchObject({ name: 'AuthRetryableFetchError', status: 0 });
  });

  it('reports a reply that is not a session as an unknown error', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, json: { unexpected: true } });
    const { auth } = newClient();

    const { error } = await auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    expect(error?.name).toBe('AuthUnknownError');
  });

  it('reports a body that is not JSON as an unknown error', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, malformed: true });
    const { auth } = newClient();

    const { error } = await auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    expect(error?.name).toBe('AuthUnknownError');
  });

  it('marks a weak password so the form can say so', async () => {
    __http.reply('POST /auth/v1/token', {
      status: 422,
      json: {
        error_code: 'weak_password',
        msg: 'too weak',
        weak_password: { reasons: ['length'] },
      },
    });
    const { auth } = newClient();

    const { error } = await auth.signInWithPassword({ email: 'a@b.co', password: 'a' });

    expect(error).toMatchObject({ name: 'AuthWeakPasswordError', code: 'weak_password' });
  });
});

describe('signUp', () => {
  it('sends the redirect and a PKCE challenge, and returns the unconfirmed user without a session', async () => {
    __http.reply('POST /auth/v1/signup', {
      status: 200,
      json: { id: 'u2', email: 'n@b.co', identities: [{ id: 'i' }] },
    });
    const { auth, items } = newClient();

    const { data, error } = await auth.signUp({
      email: 'n@b.co',
      password: 'pw',
      options: { emailRedirectTo: 'https://app/confirm' },
    });

    expect(error).toBeNull();
    expect(data.session).toBeNull();
    expect(data.user?.identities).toHaveLength(1);
    expect(__http.last().query).toBe('redirect_to=https%3A%2F%2Fapp%2Fconfirm');
    expect(lastBody()).toMatchObject({ email: 'n@b.co', code_challenge_method: 's256' });
    expect(items.has(VERIFIER_KEY)).toBe(true);
  });

  it('signs in at once when the server confirms the address itself', async () => {
    __http.reply('POST /auth/v1/signup', { status: 200, json: sessionJson('u3') });
    const { auth, events } = newClient();

    const { data } = await auth.signUp({ email: 'n@b.co', password: 'pw' });

    expect(data.session?.user.id).toBe('u3');
    await flushPromises();
    expect(eventNames(events)).toContain('SIGNED_IN');
  });

  it('returns the refusal', async () => {
    __http.reply('POST /auth/v1/signup', {
      status: 422,
      json: { error_code: 'signup_disabled', msg: 'closed' },
    });
    const { auth } = newClient();

    const { error } = await auth.signUp({ email: 'n@b.co', password: 'pw' });

    expect(error?.code).toBe('signup_disabled');
  });

  it('reports a reply with neither session nor user as unknown', async () => {
    __http.reply('POST /auth/v1/signup', { status: 200, json: {} });
    const { auth } = newClient();

    const { error } = await auth.signUp({ email: 'n@b.co', password: 'pw' });

    expect(error?.name).toBe('AuthUnknownError');
  });
});

describe('password reset and the PKCE code', () => {
  it('requests the email with a challenge and later spends the code with the stored verifier as a recovery', async () => {
    __http.reply('POST /auth/v1/recover', { status: 200, json: {} });
    __http.reply('POST /auth/v1/token', { status: 200, json: sessionJson('u4') });
    const { auth, items, events } = newClient();

    const sent = await auth.resetPasswordForEmail('a@b.co', { redirectTo: 'https://app/recover' });
    const challenge = lastBody()['code_challenge'];
    const verifier = presentOrFail(items.get(VERIFIER_KEY)).split('/')[0];
    const exchanged = await auth.exchangeCodeForSession('code-1');

    expect(sent.error).toBeNull();
    expect(typeof challenge).toBe('string');
    expect(exchanged.error).toBeNull();
    expect(__http.last().query).toBe('grant_type=pkce');
    expect(lastBody()).toEqual({ auth_code: 'code-1', code_verifier: verifier });
    expect(items.has(VERIFIER_KEY)).toBe(false);
    await flushPromises();
    expect(eventNames(events)).toContain('PASSWORD_RECOVERY');
  });

  it('spends a reset link started before the update, in the format the old client stored it', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, json: sessionJson('u4b') });
    const { auth, events } = newClient({
      'sb-fixture-auth-token-code-verifier': JSON.stringify('abc123/recovery'),
    });

    const exchanged = await auth.exchangeCodeForSession('code-1');

    expect(exchanged.error).toBeNull();
    expect(lastBody()).toEqual({ auth_code: 'code-1', code_verifier: 'abc123' });
    await flushPromises();
    expect(eventNames(events)).toContain('PASSWORD_RECOVERY');
  });

  it('returns the refusal of the recover request', async () => {
    __http.reply('POST /auth/v1/recover', {
      status: 429,
      json: { error_code: 'over_email_send_rate_limit' },
    });
    const { auth } = newClient();

    const { error } = await auth.resetPasswordForEmail('a@b.co');

    expect(error).toMatchObject({ status: 429, code: 'over_email_send_rate_limit' });
  });

  it('refuses to spend a code this device never started, without any request', async () => {
    const { auth } = newClient();

    const { error } = await auth.exchangeCodeForSession('code-1');

    expect(error?.code).toBe('pkce_code_verifier_not_found');
    expect(recordedRequests()).toHaveLength(0);
  });

  it('forgets the verifier even when the exchange is refused', async () => {
    __http.reply('POST /auth/v1/token', {
      status: REFUSED,
      json: { error_code: 'flow_state_expired' },
    });
    const { auth, items } = newClient();
    items.set(VERIFIER_KEY, 'verifier');

    const { error } = await auth.exchangeCodeForSession('code-1');

    expect(error?.code).toBe('flow_state_expired');
    expect(items.has(VERIFIER_KEY)).toBe(false);
  });
});

describe('signInWithOAuth', () => {
  it('returns the authorize url with a challenge and leaves the page alone when asked to skip the redirect', async () => {
    const { auth, navigated } = newClient();

    const { data, error } = await auth.signInWithOAuth({
      provider: 'google',
      options: { redirectTo: 'https://app/cb', skipBrowserRedirect: true },
    });

    const url = new URL(presentOrFail(data.url));
    expect(error).toBeNull();
    expect(url.origin + url.pathname).toBe('https://fixture.altune.test/auth/v1/authorize');
    expect(url.searchParams.get('provider')).toBe('google');
    expect(url.searchParams.get('redirect_to')).toBe('https://app/cb');
    expect(url.searchParams.get('code_challenge_method')).toBe('s256');
    expect(navigated).toEqual([]);
  });

  it('sends the whole page to the provider otherwise', async () => {
    const { auth, navigated } = newClient();

    const { data } = await auth.signInWithOAuth({ provider: 'google' });

    expect(navigated).toEqual([data.url]);
  });
});

describe('verifyOtp', () => {
  it.each([
    ['recovery', 'PASSWORD_RECOVERY'],
    ['signup', 'SIGNED_IN'],
  ] as const)('spends a %s link and announces %s', async (type, event) => {
    __http.reply('POST /auth/v1/verify', { status: 200, json: sessionJson('u5') });
    const { auth, events } = newClient();

    const { data, error } = await auth.verifyOtp({ type, token_hash: 'hash' });

    expect(error).toBeNull();
    expect(data.user?.id).toBe('u5');
    expect(lastBody()).toEqual({ type, token_hash: 'hash' });
    await flushPromises();
    expect(eventNames(events)).toContain(event);
  });

  it('returns an expired link as an error', async () => {
    __http.reply('POST /auth/v1/verify', { status: 403, json: { error_code: 'otp_expired' } });
    const { auth } = newClient();

    const { error } = await auth.verifyOtp({ type: 'recovery', token_hash: 'hash' });

    expect(error).toMatchObject({ status: 403, code: 'otp_expired' });
  });
});

describe('updateUser', () => {
  it('sends the new password with the access token and announces USER_UPDATED', async () => {
    __http.reply('PUT /auth/v1/user', {
      status: 200,
      json: { id: 'u6', email: 'new@altune.test' },
    });
    const { auth, items, events } = newClient();
    seed(items, 'u6');

    const { error } = await auth.updateUser({ password: 'new-pw' });

    expect(error).toBeNull();
    expect(__http.last().headers['Authorization']).toBe('Bearer access-u6');
    expect(lastBody()).toEqual({ password: 'new-pw' });
    await flushPromises();
    expect(events).toContainEqual({ event: 'USER_UPDATED', userId: 'u6' });
    expect(presentOrFail(items.get(SESSION_KEY))).toContain('new@altune.test');
  });

  it('says the session is missing when nobody is signed in', async () => {
    const { auth } = newClient();

    const { error } = await auth.updateUser({ password: 'new-pw' });

    expect(error?.name).toBe('AuthSessionMissingError');
    expect(recordedRequests()).toHaveLength(0);
  });

  it('returns a refused update', async () => {
    __http.reply('PUT /auth/v1/user', { status: 422, json: { error_code: 'same_password' } });
    const { auth, items } = newClient();
    seed(items, 'u6');

    const { error } = await auth.updateUser({ password: 'same' });

    expect(error?.code).toBe('same_password');
  });

  it('reports an unreadable user as unknown', async () => {
    __http.reply('PUT /auth/v1/user', { status: 200, json: {} });
    const { auth, items } = newClient();
    seed(items, 'u6');

    const { error } = await auth.updateUser({ password: 'pw' });

    expect(error?.name).toBe('AuthUnknownError');
  });
});

describe('signOut', () => {
  it('ends the session on the server and here, and announces SIGNED_OUT', async () => {
    __http.reply('POST /auth/v1/logout', { status: 204 });
    const { auth, items, events } = newClient();
    seed(items, 'u7');
    items.set(VERIFIER_KEY, 'pending');

    const { error } = await auth.signOut();

    expect(error).toBeNull();
    expect(__http.last().query).toBe('scope=global');
    expect(items.size).toBe(0);
    await flushPromises();
    expect(events).toContainEqual({ event: 'SIGNED_OUT', userId: null });
  });

  it('with scope others revokes the other devices and keeps this session', async () => {
    __http.reply('POST /auth/v1/logout', { status: 204 });
    const { auth, items } = newClient();
    seed(items, 'u7');

    await auth.signOut({ scope: 'others' });

    expect(__http.last().query).toBe('scope=others');
    expect(items.has(SESSION_KEY)).toBe(true);
  });

  it.each([UNAUTHORIZED, FORBIDDEN, NOT_FOUND])(
    'treats a %i from the server as already signed out',
    async (status) => {
      __http.reply('POST /auth/v1/logout', { status, json: {} });
      const { auth, items } = newClient();
      seed(items, 'u7');

      const { error } = await auth.signOut();

      expect(error).toBeNull();
      expect(items.has(SESSION_KEY)).toBe(false);
    },
  );

  it('keeps the session and returns the error when the server fails', async () => {
    __http.reply('POST /auth/v1/logout', { status: SERVER_ERROR, json: {} });
    const { auth, items } = newClient();
    seed(items, 'u7');

    const { error } = await auth.signOut();

    expect(error?.status).toBe(SERVER_ERROR);
    expect(items.has(SESSION_KEY)).toBe(true);
  });

  it('clears the local session without a request when none is stored', async () => {
    const { auth } = newClient();

    const { error } = await auth.signOut({ scope: 'local' });

    expect(error).toBeNull();
    expect(recordedRequests()).toHaveLength(0);
  });
});

describe('the stored session and its renewal', () => {
  it('returns a fresh stored session without a request', async () => {
    const { auth, items } = newClient();
    seed(items, 'u8');

    const { data } = await auth.getSession();

    expect(data.session?.user.id).toBe('u8');
    expect(recordedRequests()).toHaveLength(0);
  });

  it('treats an unreadable stored value as no session', async () => {
    const { auth, items } = newClient();
    items.set(SESSION_KEY, 'not json');

    const { data, error } = await auth.getSession();

    expect(data.session).toBeNull();
    expect(error).toBeNull();
  });

  it('renews an expiring session with its refresh token and announces TOKEN_REFRESHED', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, json: sessionJson('u8-renewed') });
    const { auth, items, events } = newClient();
    seed(items, 'u8', EXPIRING_S);

    const { data } = await auth.getSession();

    expect(data.session?.user.id).toBe('u8-renewed');
    expect(__http.last().query).toBe('grant_type=refresh_token');
    expect(lastBody()).toEqual({ refresh_token: 'refresh-u8' });
    await flushPromises();
    expect(eventNames(events)).toContain('TOKEN_REFRESHED');
  });

  it('shares one renewal between callers that ask at the same moment', async () => {
    const release = __http.hold('POST /auth/v1/token', { status: 200, json: sessionJson('u9') });
    const { auth, items } = newClient();
    seed(items, 'u9', EXPIRING_S);

    const first = auth.getSession();
    const second = auth.getSession();
    await flushPromises();
    release();
    await Promise.all([first, second]);

    expect(__http.countFor('POST /auth/v1/token')).toBe(1);
  });

  it('signs out when the server refuses the refresh token for good', async () => {
    __http.reply('POST /auth/v1/token', {
      status: REFUSED,
      json: { error_code: 'refresh_token_not_found' },
    });
    const { auth, items, events } = newClient();
    seed(items, 'u10', EXPIRING_S);

    const { data, error } = await auth.getSession();

    expect(data.session).toBeNull();
    expect(error?.code).toBe('refresh_token_not_found');
    expect(items.has(SESSION_KEY)).toBe(false);
    await flushPromises();
    expect(eventNames(events)).toContain('SIGNED_OUT');
  });

  it.each([
    ['the server is unavailable', UNAVAILABLE],
    ['the client is rate limited', RATE_LIMITED],
  ])('keeps the session when %s, so the person stays signed in', async (_label, status) => {
    __http.reply('POST /auth/v1/token', { status, json: {} });
    const { auth, items } = newClient();
    seed(items, 'u11', EXPIRING_S);

    const { error } = await auth.getSession();

    expect(error?.status).toBe(status);
    expect(items.has(SESSION_KEY)).toBe(true);
  });

  it('keeps the session when the network is down', async () => {
    __http.fail('POST /auth/v1/token');
    const { auth, items } = newClient();
    seed(items, 'u11', EXPIRING_S);

    const { error } = await auth.getSession();

    expect(error?.name).toBe('AuthRetryableFetchError');
    expect(items.has(SESSION_KEY)).toBe(true);
  });

  it('tries the renewal again later after the server was unavailable, so the person is not stuck signed out', async () => {
    jest.useFakeTimers();
    __http.replyOnce('POST /auth/v1/token', { status: UNAVAILABLE, json: {} });
    const { auth, items } = newClient();
    seed(items, 'u16', EXPIRING_S);
    await auth.getSession();
    __http.reply('POST /auth/v1/token', {
      status: 200,
      json: { ...sessionJson('u16-renewed'), expires_at: undefined },
    });

    await jest.advanceTimersByTimeAsync(RETRY_AFTER_MS);

    await flushPromises();
    expect(__http.countFor('POST /auth/v1/token')).toBe(FAILED_THEN_RETRIED);
    expect(presentOrFail(items.get(SESSION_KEY))).toContain('access-u16-renewed');
  });

  it('does not bring a session back when sign-out finished while its renewal was in flight', async () => {
    const release = __http.hold('POST /auth/v1/token', { status: 200, json: sessionJson('u17') });
    const client = newClient();
    seed(client.items, 'u17', EXPIRING_S);

    const renewal = client.auth.getSession();
    await flushPromises();
    await client.clearPersistedSession();
    release();
    await renewal;
    await flushPromises();

    expect(client.items.has(SESSION_KEY)).toBe(false);
    expect(eventNames(client.events)).not.toContain('TOKEN_REFRESHED');
  });

  it('keeps a newer session when a renewal of the previous one is refused for good', async () => {
    const release = __http.hold('POST /auth/v1/token', {
      status: REFUSED,
      json: { error_code: 'refresh_token_not_found' },
    });
    const { auth, items } = newClient();
    seed(items, 'u18', EXPIRING_S);

    const renewal = auth.getSession();
    await flushPromises();
    seed(items, 'u18-newer');
    release();
    const { data } = await renewal;

    expect(presentOrFail(items.get(SESSION_KEY))).toContain('access-u18-newer');
    expect(data.session?.user.id).toBe('u18-newer');
  });

  it('renews on its own shortly before the access token expires', async () => {
    jest.useFakeTimers();
    __http.reply('POST /auth/v1/token', {
      status: 200,
      json: { ...sessionJson('u12-renewed'), expires_at: undefined },
    });
    const { auth, items } = newClient();
    seed(items, 'u12');
    await auth.getSession();
    expect(__http.countFor('POST /auth/v1/token')).toBe(0);

    await jest.advanceTimersByTimeAsync(HOUR_S * MS_PER_SECOND);

    expect(__http.countFor('POST /auth/v1/token')).toBe(1);
  });

  it('does not renew a session that sign-out already removed from storage', async () => {
    jest.useFakeTimers();
    __http.reply('POST /auth/v1/token', { status: 200, json: sessionJson('u13-renewed') });
    const client = newClient();
    seed(client.items, 'u13');
    await client.auth.getSession();

    await client.clearPersistedSession();
    await jest.advanceTimersByTimeAsync(HOUR_S * MS_PER_SECOND);

    expect(__http.countFor('POST /auth/v1/token')).toBe(0);
  });
});

describe('onAuthStateChange', () => {
  it('tells a new listener the stored session as INITIAL_SESSION', async () => {
    const { auth, items } = newClient();
    seed(items, 'u14');
    const heard: Event[] = [];

    auth.onAuthStateChange((event, session) =>
      heard.push({ event, userId: session?.user.id ?? null }),
    );
    await flushPromises();

    expect(heard).toEqual([{ event: 'INITIAL_SESSION', userId: 'u14' }]);
  });

  it('stops telling a listener that unsubscribed, and survives a listener that throws', async () => {
    __http.reply('POST /auth/v1/token', { status: 200, json: sessionJson('u15') });
    const { auth } = newClient();
    const heard: string[] = [];
    auth.onAuthStateChange(() => {
      throw new Error('listener bug');
    });
    const { data } = auth.onAuthStateChange((event) => heard.push(event));
    await flushPromises();
    heard.length = 0;
    data.subscription.unsubscribe();

    await auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });

    expect(heard).toEqual([]);
  });
});
