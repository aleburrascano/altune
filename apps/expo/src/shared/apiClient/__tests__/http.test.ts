import { NetworkError } from '@shared/apiClient';
import { TEST_API_BASE, testApiClient } from '@testing/test/api';
import { installSessionLookup } from '@shared/apiClient/__tests__/sessionLookup';

const { __http } = require('@testing/doubles/fetch.js');
const { apiSendWithoutSession } = testApiClient;

const PATH = '/v1/public/auth-failures';
const TIMEOUT_MS = 5_000;

function sendReport(): Promise<void> {
  return apiSendWithoutSession(PATH, { reason: 'network' }, TIMEOUT_MS);
}

describe('apiSendWithoutSession', () => {
  beforeEach(() => {
    installSessionLookup();
  });

  it('posts the JSON body to the API with no Authorization header', async () => {
    __http.reply(`POST ${PATH}`, { status: 204 });

    await sendReport();

    const request = __http.last();
    expect(request.url).toBe(`${TEST_API_BASE}${PATH}`);
    expect(request.method).toBe('POST');
    expect(JSON.parse(request.body)).toEqual({ reason: 'network' });
    expect(Object.keys(request.headers).map((name) => name.toLowerCase())).toEqual([
      'content-type',
    ]);
  });

  it('does not throw for a refused status, the caller only needs the attempt', async () => {
    __http.reply(`POST ${PATH}`, { status: 429 });

    await expect(sendReport()).resolves.toBeUndefined();
  });

  it('rejects with a transport NetworkError when the server is unreachable', async () => {
    __http.fail(`POST ${PATH}`);

    await expect(sendReport()).rejects.toMatchObject({
      name: 'NetworkError',
      failure: 'transport',
    });
  });

  it('rejects with a timeout NetworkError when the server does not answer in time', async () => {
    jest.useFakeTimers();
    __http.hang(`POST ${PATH}`);

    const assertion = expect(sendReport()).rejects.toBeInstanceOf(NetworkError);
    await jest.advanceTimersByTimeAsync(TIMEOUT_MS);

    await assertion;
    jest.useRealTimers();
  });
});
