import { Platform } from 'react-native';

import { supabase } from '@shared/auth';
import { RootLayout } from '@/mobile';
import { createAppApiClient } from '@/mobile/wiring/appApiClient';
import { publicEnv } from '@/mobile/wiring/publicEnv';

const { __http } = require('@testing/doubles/fetch.js');

const AUTH_FETCH_TIMEOUT_MS = 10_000;

afterEach(() => {
  jest.useRealTimers();
});

describe('RootLayout — the app installs its own auth client at startup', () => {
  it('hands auth the client the app built, whose requests give up at the fetch deadline', async () => {
    expect(RootLayout).toEqual(expect.any(Function));
    await supabase.auth.getSession();
    jest.useFakeTimers();
    __http.hang('POST /auth/v1/token');

    const attempt = supabase.auth.signInWithPassword({ email: 'a@b.co', password: 'pw' });
    await jest.advanceTimersByTimeAsync(AUTH_FETCH_TIMEOUT_MS);

    await expect(attempt).resolves.toMatchObject({
      error: { name: 'AuthRetryableFetchError' },
    });
  });
});

const STARTS_WITH_THE_SHORT_COMMIT = /^0123456789ab\//;

function afterStartupWith<T>(env: Record<string, string>, read: () => T): T {
  const previous = Object.fromEntries(
    Object.keys(env).map((name) => [name, publicEnv(process.env[name])]),
  );
  Object.assign(process.env, env);
  let value!: T;
  try {
    jest.isolateModules(() => {
      require('@/mobile');
      value = read();
    });
  } finally {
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

describe('createAppApiClient — the app builds its API client from EXPO_PUBLIC_API_URL', () => {
  it('sends requests to the base the build was given', () => {
    expect(
      createAppApiClient('https://altune.example.org', 'release', null).url('/v1/tracks'),
    ).toBe('https://altune.example.org/v1/tracks');
  });

  it('stops a release build that has no base, naming the variable', () => {
    expect(() => createAppApiClient(undefined, 'release', null)).toThrow('EXPO_PUBLIC_API_URL');
  });

  it('sends a release web build to the origin that served the page', () => {
    expect(
      createAppApiClient('https://altune.duckdns.org', 'release', 'https://altune.app').url(
        '/v1/tracks',
      ),
    ).toBe('https://altune.app/v1/tracks');
  });

  it('keeps the configured base in a development web build', () => {
    expect(
      createAppApiClient('http://127.0.0.1:8000', 'dev', 'http://localhost:8081').url('/v1/tracks'),
    ).toBe('http://127.0.0.1:8000/v1/tracks');
  });
});

describe('RootLayout — the app installs its build from EXPO_PUBLIC_BUILD_COMMIT at startup', () => {
  it('names the build commit in the telemetry version', () => {
    const version = afterStartupWith({ EXPO_PUBLIC_BUILD_COMMIT: '0123456789abcdef' }, () =>
      require('@shared/device').telemetryVersion(),
    );
    expect(version).toMatch(STARTS_WITH_THE_SHORT_COMMIT);
  });

  it('names the platform the app runs on', () => {
    const platform = afterStartupWith({}, () => require('@shared/device').platformName());
    expect(platform).toBe(Platform.OS);
  });
});
