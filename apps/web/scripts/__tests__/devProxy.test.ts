import { describe, expect, it } from 'vitest';
import { pointOriginAt, proxyTo } from '#scripts/devProxy';

const API_URL = 'https://api.altune.test/v1';
const PROXIED_PATH_COUNT = 3;

describe('proxyTo', () => {
  it('proxies nothing when no API is set', () => {
    expect(proxyTo(undefined)).toEqual({});
    expect(proxyTo('')).toEqual({});
  });

  it('sends the auth, API and health paths to the API and rewrites the host', () => {
    const proxy = proxyTo(API_URL);

    expect(Object.keys(proxy)).toEqual(['/auth', '/v1', '/health']);
    expect(proxy['/auth']).toMatchObject({ target: API_URL, changeOrigin: true, secure: true });
  });

  it('hands every proxied path a hook that rewrites the request origin', () => {
    const hooks = Object.values(proxyTo(API_URL)).map((options) => options.configure);

    expect(hooks).toHaveLength(PROXIED_PATH_COUNT);
    for (const hook of hooks) expect(hook).toBeTypeOf('function');
  });
});

describe('pointOriginAt', () => {
  it('sets the origin header to the API origin so the API sees a same-origin call', () => {
    const headers = new Map<string, string>();

    pointOriginAt('https://api.altune.test')({
      setHeader: (name, value) => headers.set(name, value),
    });

    expect(headers.get('origin')).toBe('https://api.altune.test');
  });
});
