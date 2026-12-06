import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { fetchWithinAuthDeadline } from '@shared/auth/adapters/http/authFetch';
import type { AuthFetch } from '@shared/auth';
import { flushPromises } from '@testing/flushPromises';

const DEADLINE_MS = 10_000;
const URL_UNDER_TEST = 'https://altune.app/auth/v1/token';

function abortError(): Error {
  return new DOMException('The operation was aborted.', 'AbortError');
}

function neverAnswers(): AuthFetch {
  return (_url, init) =>
    new Promise<Response>((_resolve, reject) => {
      init?.signal?.addEventListener('abort', () => {
        reject(abortError());
      });
    });
}

describe('fetchWithinAuthDeadline', () => {
  beforeEach(() => {
    vi.useFakeTimers();
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it('aborts a request that is still unanswered after 10 seconds', async () => {
    const outcome = fetchWithinAuthDeadline(neverAnswers())(URL_UNDER_TEST);
    const assertion = expect(outcome).rejects.toMatchObject({ name: 'AbortError' });

    await vi.advanceTimersByTimeAsync(DEADLINE_MS - 1);
    await vi.advanceTimersByTimeAsync(1);

    await assertion;
  });

  it('lets an answered request through and leaves no timer running once its body is read', async () => {
    function answers(): Promise<Response> {
      return Promise.resolve(new Response('{"ok":true}', { status: 200 }));
    }

    const response = await fetchWithinAuthDeadline(answers)(URL_UNDER_TEST);
    await flushPromises();

    expect(await response.json()).toEqual({ ok: true });
    expect(vi.getTimerCount()).toBe(0);
  });

  it('leaves no timer running when the request fails before any answer', async () => {
    function unreachable(): Promise<Response> {
      return Promise.reject(new TypeError('Failed to fetch'));
    }

    await expect(fetchWithinAuthDeadline(unreachable)(URL_UNDER_TEST)).rejects.toThrow(
      'Failed to fetch',
    );

    expect(vi.getTimerCount()).toBe(0);
  });

  it('aborts when the caller aborts', async () => {
    const caller = new AbortController();
    const outcome = fetchWithinAuthDeadline(neverAnswers())(URL_UNDER_TEST, {
      signal: caller.signal,
    });
    const assertion = expect(outcome).rejects.toMatchObject({ name: 'AbortError' });

    caller.abort();

    await assertion;
  });

  it('passes the request on unchanged apart from its signal', async () => {
    const seen: RequestInit[] = [];
    function records(_url: string, init?: RequestInit): Promise<Response> {
      if (init !== undefined) seen.push(init);
      return Promise.resolve(new Response(null, { status: 204 }));
    }

    await fetchWithinAuthDeadline(records)(URL_UNDER_TEST, { method: 'POST', body: '{}' });

    expect(seen[0]).toMatchObject({ method: 'POST', body: '{}' });
    expect(seen[0]?.signal).toBeInstanceOf(AbortSignal);
  });
});
