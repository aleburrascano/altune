import { createQueryClient, createTransientRetryOptions } from '@shared/query';
import { testTelemetry } from '@testing/test/services';

const A_MIDDLE_RANDOM = 0.5;
const SECOND_RETRY = 2;

function random(): number {
  return A_MIDDLE_RANDOM;
}

describe('createQueryClient()', () => {
  it('gives every query the app-wide retry policy and backoff, drawn from the random it is given', () => {
    const queries = createQueryClient({ random }, testTelemetry).getDefaultOptions().queries;
    const expected = createTransientRetryOptions({ random });
    const failure = new Error('x');
    const retry = queries?.retry;
    const retryDelay = queries?.retryDelay;

    if (typeof retry !== 'function' || typeof retryDelay !== 'function') {
      throw new Error('the app client sets retry and retryDelay as functions');
    }
    expect(retry(0, failure)).toBe(expected.retry(0, failure));
    expect(retryDelay(SECOND_RETRY, failure)).toBe(expected.retryDelay(SECOND_RETRY, failure));
  });

  it('serves a read from the cache for 30 seconds, then fetches again', async () => {
    const FRESH_FOR_MS = 30_000;
    jest.useFakeTimers({ now: 0 });
    try {
      const client = createQueryClient({ random }, testTelemetry);
      let fetches = 0;
      async function fetchAlbums(): Promise<string> {
        fetches += 1;
        return 'albums';
      }
      function read(): Promise<string> {
        return client.fetchQuery({ queryKey: ['albums'], queryFn: fetchAlbums });
      }

      await read();
      jest.setSystemTime(FRESH_FOR_MS - 1);
      await read();
      expect(fetches).toBe(1);

      jest.setSystemTime(FRESH_FOR_MS + 1);
      await read();
      expect(fetches).toBe(1 + 1);
      client.clear();
    } finally {
      jest.useRealTimers();
    }
  });
});
