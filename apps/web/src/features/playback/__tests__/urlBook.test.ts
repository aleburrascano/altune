import type { AudioUrlsPort } from '@features/playback/ports/playbackPorts';
import { createUrlBook } from '@features/playback/shell/urlBook';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';

const HOUR_MS = 3_600_000;
const TWO_HOURS_MS = 7_200_000;
const MINUTE_MS = 60_000;
const NEARLY_EXPIRED_MINUTES = 56;
const NEARLY_EXPIRED_MS = NEARLY_EXPIRED_MINUTES * MINUTE_MS;
const TWO_REQUESTS = 2;

interface Book {
  readonly book: ReturnType<typeof createUrlBook>;
  readonly requests: (readonly string[])[];
  readonly origins: string[];
  readonly clock: { at: number };
  readonly audio: { version: string };
  readonly changed: (readonly [string, string])[];
}

function bookOf(prefetchEnabled = true): Book {
  const requests: (readonly string[])[] = [];
  const origins: string[] = [];
  const changed: (readonly [string, string])[] = [];
  const clock = { at: 0 };
  const audio = { version: 'v1' };
  const urls: AudioUrlsPort = {
    resolve: (ids) => {
      requests.push(ids);
      return Promise.resolve({
        urls: ids.map((trackId) => ({
          trackId,
          url: `https://audio.example/${trackId}?at=${String(clock.at)}`,
          expiresAt: clock.at + HOUR_MS,
          version: audio.version,
        })),
        prefetchEnabled,
      });
    },
  };
  return {
    requests,
    origins,
    clock,
    audio,
    changed,
    book: createUrlBook({
      onVersionChange: (trackId, version) => {
        changed.push([trackId, version]);
      },
      urls,
      connection: {
        warm: (url) => {
          origins.push(url);
        },
      },
      now: () => clock.at,
    }),
  };
}

beforeEach(() => {
  vi.useFakeTimers();
});

afterEach(() => {
  vi.useRealTimers();
});

describe('the presigned url book', () => {
  it('hands out a url fetched ahead of time without asking again', async () => {
    const { book, requests } = bookOf();
    book.warm(['a']);
    await vi.advanceTimersByTimeAsync(0);

    const taken = await book.take('a');

    expect(taken.prefetched).toBe(true);
    expect(requests).toEqual([['a']]);
  });

  it('asks for a url the first time a track is wanted', async () => {
    const { book, requests } = bookOf();

    const taken = await book.take('a');

    expect(taken.prefetched).toBe(false);
    expect(requests).toEqual([['a']]);
  });

  it('tells the connection warmer about the storage host as soon as urls arrive', async () => {
    const { book, origins } = bookOf();
    book.warm(['a']);
    await vi.advanceTimersByTimeAsync(0);

    expect(origins).toContain('https://audio.example/a?at=0');
  });

  it('refreshes the urls it is holding before they expire', async () => {
    const { book, requests, clock } = bookOf();
    book.warm(['a']);
    await vi.advanceTimersByTimeAsync(0);
    expect(requests).toHaveLength(1);

    clock.at = NEARLY_EXPIRED_MS;
    await vi.advanceTimersByTimeAsync(NEARLY_EXPIRED_MS);

    expect(requests.at(-1)).toEqual(['a']);
    expect(requests.length).toBeGreaterThan(1);
  });

  it('does not use an expired url and fetches a new one', async () => {
    const { book, requests, clock } = bookOf();
    await book.take('a');
    clock.at = HOUR_MS;

    const taken = await book.take('a');

    expect(taken.prefetched).toBe(false);
    expect(requests).toHaveLength(TWO_REQUESTS);
  });

  it('drops a reply that arrives after the book was cleared on sign out', async () => {
    const { book, requests } = bookOf();
    book.warm(['a']);
    book.clear();
    await vi.advanceTimersByTimeAsync(0);

    const taken = await book.take('a');

    expect(taken.prefetched).toBe(false);
    expect(requests).toHaveLength(TWO_REQUESTS);
  });

  it('hands out the version of the audio with its url', async () => {
    const { book } = bookOf();

    expect((await book.take('a')).version).toBe('v1');
  });

  it('says when a refetched url carries a new audio version, and not when it is the same', async () => {
    const { book, clock, audio, changed } = bookOf();
    await book.take('a');
    clock.at = HOUR_MS;
    await book.take('a');
    expect(changed).toEqual([]);

    audio.version = 'v2';
    clock.at = TWO_HOURS_MS;
    const taken = await book.take('a');

    expect(taken.version).toBe('v2');
    expect(changed).toEqual([['a', 'v2']]);
  });

  it('stops prefetching when the server turns it off', async () => {
    const { book } = bookOf(false);
    await book.take('a');

    expect(book.allowsPrefetch()).toBe(false);
  });
});
