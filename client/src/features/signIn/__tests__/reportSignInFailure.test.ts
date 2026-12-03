import { apiBase } from '@shared/apiConfig';
import { appVersion } from '@shared/device';
import { setLogger } from '@shared/log';
import { flushOutbox } from '@shared/telemetry';

import { httpAuthPort } from '@features/signIn/adapters/http/signInHttp';
import { createSupabaseAuthMock } from '@features/signIn/__tests__/authTestUtils';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';
import { flushPromises } from '@testing/flushPromises';
import { installFetch, parseJson, partialOf, presentOrFail } from '@testing/typedDoubles';

const { reportSignInFailure } = httpAuthPort;
const { getSession } = createSupabaseAuthMock('getSession');

const realFetch = global.fetch;
const fetchMock = jest.fn<Promise<unknown>, [string, RequestInit | undefined]>();

beforeEach(() => {
  fetchMock.mockReset().mockResolvedValue({ status: 204 });
  installFetch((url, init) => partialOf<Promise<Response>>(fetchMock(url, init)));
  getSession.mockResolvedValue({ data: { session: { access_token: 'tok' } }, error: null });
});

afterEach(() => {
  global.fetch = realFetch;
});

describe('reportSignInFailure: the anonymous pre-session report', () => {
  it('posts exactly the reason and app version, with no Authorization header', () => {
    reportSignInFailure('invalid_credentials');

    expect(fetchMock).toHaveBeenCalledTimes(1);
    const [url, init] = presentOrFail(fetchMock.mock.calls[0]);
    expect(url).toBe(`${apiBase()}/v1/public/auth-failures`);
    expect(init?.method).toBe('POST');
    expect(parseJson(String(init?.body))).toEqual({
      reason: 'invalid_credentials',
      app_version: appVersion(),
    });
    expect([...new Headers(init?.headers).keys()]).toEqual(['content-type']);
  });

  it.each([
    ['a rejected fetch', () => fetchMock.mockRejectedValue(new Error('offline'))],
    ['a 429', () => fetchMock.mockResolvedValue({ status: 429 })],
    ['a 500', () => fetchMock.mockResolvedValue({ status: 500 })],
  ])('swallows %s and never retries or queues it', async (_name, arrange) => {
    arrange();

    expect(() => reportSignInFailure('network')).not.toThrow();
    await flushPromises();

    await flushOutbox();

    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('swallows a synchronous throw from fetch', () => {
    fetchMock.mockImplementation(() => {
      throw new Error('boom');
    });

    expect(() => reportSignInFailure('unknown')).not.toThrow();
  });

  it('aborts a hanging request after 5 seconds', () => {
    jest.useFakeTimers();
    fetchMock.mockReturnValue(new Promise(() => undefined));

    reportSignInFailure('network');
    const signal = presentOrFail(fetchMock.mock.calls[0]?.[1]?.signal);
    expect(signal.aborted).toBe(false);
    jest.advanceTimersByTime(5_000);

    expect(signal.aborted).toBe(true);
    jest.useRealTimers();
  });
});

describe('reportSignInFailure', () => {
  afterEach(() => {
    setLogger();
  });

  it('logs a warning with the reason and error detail when the report is not delivered', async () => {
    fetchMock.mockRejectedValue(new Error('offline'));
    const logs = recordLogs();

    reportSignInFailure('network');
    await flushPromises();

    expect(logs.warnings).toEqual([
      [
        '[auth] sign-in failure report not delivered',
        {
          reason: 'network',
          name: 'NetworkError',
          message: 'API /v1/public/auth-failures is unreachable',
        },
      ],
    ]);
  });
});
