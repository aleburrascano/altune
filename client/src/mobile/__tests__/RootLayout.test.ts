import { Platform } from 'react-native';

import { signInTestUser } from '@testing/signInTestUser';
import { lastRequest } from '@testing/typedDoubles';
import { testApiAuth, testDevice, testExpiry } from '@testing/testServices';
import { createEnvDevice } from '@/mobile/wiring/appDevice';
import { createRootAuth } from '@/mobile/wiring/rootAuth';
import { createAppApiClient } from '@/mobile/wiring/appApiClient';
import { publicEnv } from '@/mobile/wiring/publicEnv';

const { __http } = require('@testing/doubles/fetch.js');

const AUTH_FETCH_TIMEOUT_MS = 10_000;

const SESSION = { auth: testApiAuth, expiry: testExpiry, device: testDevice };

afterEach(() => {
  jest.useRealTimers();
});

describe('RootLayout — the app builds its own auth client at startup', () => {
  it('builds the root auth with the app auth parts, whose requests give up at the fetch deadline', async () => {
    const { auth } = createRootAuth({
      url: publicEnv(process.env.EXPO_PUBLIC_SUPABASE_URL),
      anonKey: publicEnv(process.env.EXPO_PUBLIC_SUPABASE_ANON_KEY),
    });
    await auth.getSession();
    jest.useFakeTimers();
    __http.hang('POST /auth/v1/token');

    const attempt = auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });
    await jest.advanceTimersByTimeAsync(AUTH_FETCH_TIMEOUT_MS);

    await expect(attempt).resolves.toMatchObject({
      error: { name: 'AuthRetryableFetchError' },
    });
  });
});

function keepGlobalFetch(): () => void {
  const fetchBefore = Object.getOwnPropertyDescriptor(globalThis, 'fetch');
  return () => {
    if (fetchBefore !== undefined) Object.defineProperty(globalThis, 'fetch', fetchBefore);
  };
}

function afterStartupWith<T>(env: Record<string, string>, read: () => T): T {
  const previous = Object.fromEntries(
    Object.keys(env).map((name) => [name, publicEnv(process.env[name])]),
  );
  Object.assign(process.env, env);
  const restoreFetchTheAppReplaces = keepGlobalFetch();
  let value!: T;
  try {
    jest.isolateModules(() => {
      require('@/mobile');
      value = read();
    });
  } finally {
    restoreFetchTheAppReplaces();
    for (const [name, before] of Object.entries(previous)) {
      if (before === undefined) delete process.env[name];
      else process.env[name] = before;
    }
  }
  return value;
}

describe('RootLayout — the app reads its auth configuration from the environment at startup', () => {
  it('starts with the configured Supabase URL and anon key', () => {
    expect(() => afterStartupWith({}, () => undefined)).not.toThrow();
  });

  it('fails fast naming the variable when the Supabase URL is empty', () => {
    expect(() => afterStartupWith({ EXPO_PUBLIC_SUPABASE_URL: '' }, () => undefined)).toThrow(
      'EXPO_PUBLIC_SUPABASE_URL',
    );
  });
});

describe('createAppApiClient — the app builds its API client from its build target', () => {
  it('sends a native release build to its configured EXPO_PUBLIC_API_URL', () => {
    expect(
      createAppApiClient(
        {
          apiUrl: 'https://altune.example.org',
          mode: 'release',
          surface: 'native',
          pageOrigin: null,
        },
        SESSION,
      ).url('/v1/tracks'),
    ).toBe('https://altune.example.org/v1/tracks');
  });

  it('stops a native release build that has no base, naming the variable', () => {
    expect(() =>
      createAppApiClient(
        {
          apiUrl: undefined,
          mode: 'release',
          surface: 'native',
          pageOrigin: null,
        },
        SESSION,
      ),
    ).toThrow('EXPO_PUBLIC_API_URL');
  });

  it('sends a release web build with no configured URL to the origin that served the page', () => {
    expect(
      createAppApiClient(
        {
          apiUrl: undefined,
          mode: 'release',
          surface: 'web',
          pageOrigin: 'https://altune.app',
        },
        SESSION,
      ).url('/v1/tracks'),
    ).toBe('https://altune.app/v1/tracks');
  });

  it('stops a release web build that has no page origin, without naming the variable', () => {
    function start(): unknown {
      return createAppApiClient(
        {
          apiUrl: 'https://altune.duckdns.org',
          mode: 'release',
          surface: 'web',
          pageOrigin: null,
        },
        SESSION,
      );
    }
    expect(start).toThrow('page origin');
    expect(start).not.toThrow('EXPO_PUBLIC_API_URL');
  });

  it('keeps the configured base in a development web build', () => {
    expect(
      createAppApiClient(
        {
          apiUrl: 'http://127.0.0.1:8000',
          mode: 'dev',
          surface: 'web',
          pageOrigin: 'http://localhost:8081',
        },
        SESSION,
      ).url('/v1/tracks'),
    ).toBe('http://127.0.0.1:8000/v1/tracks');
  });
});

describe('createEnvDevice — the build commit in the environment reaches the request header', () => {
  const SHORT_COMMIT_IN_HEADER = /^0123456789ab\//;
  const NO_COMMIT_IN_HEADER = /^dev/;

  async function appVersionSentWith(env: Record<string, string>): Promise<string | undefined> {
    const previous = publicEnv(process.env.EXPO_PUBLIC_BUILD_COMMIT);
    Object.assign(process.env, env);
    try {
      const device = createEnvDevice('android');
      await signInTestUser();
      __http.reply('GET /v1/library/tracks', { status: 200, json: [] });
      const client = createAppApiClient(
        {
          apiUrl: 'https://altune.example.org',
          mode: 'release',
          surface: 'native',
          pageOrigin: null,
        },
        { auth: testApiAuth, expiry: testExpiry, device },
      );
      await client.apiFetch('/v1/library/tracks');
      return lastRequest().headers['X-Altune-App-Version'];
    } finally {
      if (previous === undefined) delete process.env.EXPO_PUBLIC_BUILD_COMMIT;
      else process.env.EXPO_PUBLIC_BUILD_COMMIT = previous;
    }
  }

  it('sends the commit named by EXPO_PUBLIC_BUILD_COMMIT', async () => {
    await expect(
      appVersionSentWith({ EXPO_PUBLIC_BUILD_COMMIT: '0123456789abcdef' }),
    ).resolves.toMatch(SHORT_COMMIT_IN_HEADER);
  });

  it('sends a dev version when the environment names no commit', async () => {
    delete process.env.EXPO_PUBLIC_BUILD_COMMIT;
    await expect(appVersionSentWith({})).resolves.toMatch(NO_COMMIT_IN_HEADER);
  });
});

describe('createEnvDevice — the app builds its device from the platform it runs on', () => {
  it('names the platform the app runs on', () => {
    expect(createEnvDevice(Platform.OS).platformName()).toBe(Platform.OS);
  });

  it('reads the version from the expo runtime', () => {
    expect(createEnvDevice('ios').appVersion()).not.toBe('dev');
  });
});
