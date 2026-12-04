import { resolveApiBase, type ApiBaseSource, type BuildMode } from '@shared/apiConfig';

const NAMES_THE_VARIABLE = /EXPO_PUBLIC_API_URL/;

function configured(value: string | undefined, mode: BuildMode): ApiBaseSource {
  return { kind: 'configured', mode, value };
}

function pageOrigin(origin: string | null): ApiBaseSource {
  return { kind: 'page-origin', origin };
}

describe('resolveApiBase startup validation', () => {
  it('keeps the loopback default for a development build with no EXPO_PUBLIC_API_URL', () => {
    expect(resolveApiBase(configured(undefined, 'dev'))).toBe('http://127.0.0.1:8000');
  });

  it('uses a well-formed EXPO_PUBLIC_API_URL in a production build', () => {
    expect(resolveApiBase(configured('https://altune.example.org', 'release'))).toBe(
      'https://altune.example.org',
    );
  });

  it('accepts a host with a port and a path prefix', () => {
    expect(resolveApiBase(configured('http://192.168.1.20:8000/api', 'dev'))).toBe(
      'http://192.168.1.20:8000/api',
    );
  });

  it.each([[undefined], ['']])(
    'fails at startup, naming the variable, when a production build has %p',
    (value) => {
      expect(() => resolveApiBase(configured(value, 'release'))).toThrow(
        'Missing required environment variable EXPO_PUBLIC_API_URL',
      );
    },
  );

  it('treats an empty value in a development build as unset rather than as a relative base', () => {
    expect(resolveApiBase(configured('', 'dev'))).toBe('http://127.0.0.1:8000');
  });

  it.each([
    ['http://altune.example.org'],
    ['http://altune.example.org:8000/api'],
    ['http://192.168.1.20:8000'],
    ['http://127.0.0.1.altune.example.org'],
    ['http://localhost.altune.example.org'],
    ['http://127.0.0.1@altune.example.org'],
    ['http://altune.example.org/localhost'],
  ])('fails at startup for the plaintext remote base %p in a production build', (value) => {
    expect(() => resolveApiBase(configured(value, 'release'))).toThrow(
      `Insecure EXPO_PUBLIC_API_URL "${value}": a release build requires https:// for a remote host`,
    );
  });

  it.each([
    ['http://127.0.0.1:8000'],
    ['http://localhost:8000'],
    ['http://[::1]:8000'],
    ['http://localhost'],
  ])('keeps accepting the on-device base %p in a production build', (value) => {
    expect(resolveApiBase(configured(value, 'release'))).toBe(value);
  });

  it('keeps accepting a plaintext LAN base in a development build', () => {
    expect(resolveApiBase(configured('http://192.168.1.20:8000', 'dev'))).toBe(
      'http://192.168.1.20:8000',
    );
  });

  it.each([
    ['altune.example.org'],
    ['ftp://altune.example.org'],
    ['https://'],
    ['https://altune.example.org/'],
    [' https://altune.example.org'],
    ['https://altune.example.org?x=1'],
  ])('fails at startup, naming the variable, for the malformed value %p', (value) => {
    expect(() => resolveApiBase(configured(value, 'dev'))).toThrow(NAMES_THE_VARIABLE);
    expect(() => resolveApiBase(configured(value, 'release'))).toThrow(NAMES_THE_VARIABLE);
  });
});

describe('resolveApiBase for a page origin', () => {
  it('uses the origin that served the page', () => {
    expect(resolveApiBase(pageOrigin('https://altune.app'))).toBe('https://altune.app');
  });

  it.each([[null], ['']])('fails at startup, naming the page origin, for %p', (origin) => {
    expect(() => resolveApiBase(pageOrigin(origin))).toThrow(
      'A release web build takes its API base from the page origin, and there is none',
    );
  });

  it('fails for a plaintext remote origin, naming the page origin and not the variable', () => {
    function attempt(): string {
      return resolveApiBase(pageOrigin('http://altune.app'));
    }
    expect(attempt).toThrow('Insecure page origin "http://altune.app"');
    expect(attempt).not.toThrow(NAMES_THE_VARIABLE);
  });

  it('fails for a malformed origin, naming the page origin and not the variable', () => {
    function attempt(): string {
      return resolveApiBase(pageOrigin('null'));
    }
    expect(attempt).toThrow('Invalid page origin "null"');
    expect(attempt).not.toThrow(NAMES_THE_VARIABLE);
  });
});
