import React from 'react';
import { instanceOrFail } from '@testing/typedDoubles';
import { QueryClient } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import { makeWrapper } from '@testing/makeWrapper';
import { retryOptionsWithJitter } from '@testing/retryOptions';
import { signInTestUser } from '@testing/signInTestUser';
import { httpSettingsPort } from '@testing/test/api';
import type { BackfillFeaturedResult } from '@features/settings/core/backfillResult';
import { useBackfillFeatured } from '@features/settings/view/useBackfillFeatured';
import { SettingsProvider, useSettingsPort } from '@features/settings/view/settings/Provider';
import { settingsPinned } from '@testing/fakes/offline/testOffline';
import { createMemorySettingsPort } from '@testing/fakes/settings/inMemorySettingsPort';
import type { SettingsPort } from '@features/settings/ports/ports';
import { idleClearHistory } from '@features/settings/__tests__/fakes';
import { ApiError, NetworkError } from '@shared/apiClient';
import { LONG_REQUEST_TIMEOUT_MS, REQUEST_TIMEOUT_MS } from '@shared/apiConfig';
const { __http, fakeFetch } = require('@testing/doubles/fetch.js');

const BACKFILL_PATH = '/v1/tracks/featured-backfill';
const SERVER_ERROR_STATUS = 500;
const BAD_REQUEST_STATUS = 400;
const ELAPSED_PLUS_GUARD_MS = 2;

interface WrapperProps {
  children: React.ReactNode;
}

interface RecordedRequest {
  path: string;
  query: string;
}

const donePage: BackfillFeaturedResult = {
  scanned: 3,
  updated: 1,
  truncated: false,
  nextOffset: 0,
};
const firstPage: BackfillFeaturedResult = {
  scanned: 2,
  updated: 2,
  truncated: true,
  nextOffset: 2,
};

function wireOf(page: BackfillFeaturedResult) {
  return {
    scanned: page.scanned,
    updated: page.updated,
    truncated: page.truncated,
    next_offset: page.nextOffset,
  };
}

function serveOverHttp(pages: BackfillFeaturedResult[]): SettingsPort {
  pages.forEach((page) => __http.replyOnce(`POST ${BACKFILL_PATH}`, { json: wireOf(page) }));
  __http.replyOnce(`POST ${BACKFILL_PATH}`, {
    status: SERVER_ERROR_STATUS,
    json: { error: { code: 'internal', message: 'boom' } },
  });
  return httpSettingsPort;
}

beforeEach(async () => {
  await signInTestUser();
});

afterEach(() => {
  __http.reset();
  global.fetch = fakeFetch;
});

describe.each<[string, (pages: BackfillFeaturedResult[]) => SettingsPort]>([
  ['createMemorySettingsPort', (pages) => createMemorySettingsPort({ pages })],
  ['httpSettingsPort over HTTP', serveOverHttp],
])('%s satisfies the SettingsPort contract', (_name, seededPort) => {
  it('serves one page', async () => {
    const port = seededPort([donePage]);

    expect(await port.backfillFeaturedArtists()).toEqual(donePage);
  });

  it('serves several pages in order until the last is not truncated', async () => {
    const port = seededPort([firstPage, donePage]);

    const first = await port.backfillFeaturedArtists();
    const second = await port.backfillFeaturedArtists(first.nextOffset);

    expect([first, second]).toEqual([firstPage, donePage]);
  });

  it('rejects when the server fails', async () => {
    const port = seededPort([]);

    await expect(port.backfillFeaturedArtists()).rejects.toBeInstanceOf(Error);
  });
});

describe('useBackfillFeatured on the memory fake', () => {
  it('totals every seeded page with no apiClient mock', async () => {
    const queryClient = new QueryClient();
    const port = createMemorySettingsPort({ pages: [firstPage, donePage] });
    const Query = makeWrapper(queryClient);
    function wrapper({ children }: WrapperProps) {
      return React.createElement(
        Query,
        null,
        SettingsProvider({
          port,
          clearHistory: idleClearHistory,
          downloads: settingsPinned,
          children,
        }),
      );
    }

    const { result } = renderHook(() => useBackfillFeatured(retryOptionsWithJitter()), { wrapper });
    act(() => {
      result.current.mutate();
    });

    await waitFor(() => expect(result.current.isSuccess).toBe(true));
    expect(result.current.data).toMatchObject({ scanned: 5, updated: 3, truncated: false });
  });
});

describe('httpSettingsPort on the wire', () => {
  it('sends no offset on the first call and the previous next offset on the next', async () => {
    __http.replyOnce(`POST ${BACKFILL_PATH}`, {
      json: { scanned: 2, updated: 2, truncated: true, next_offset: 2 },
    });
    __http.replyOnce(`POST ${BACKFILL_PATH}`, {
      json: { scanned: 3, updated: 1, truncated: false, next_offset: 0 },
    });

    const first = await httpSettingsPort.backfillFeaturedArtists();
    await httpSettingsPort.backfillFeaturedArtists(first.nextOffset);

    expect(__http.requests.map((r: RecordedRequest) => r.query)).toEqual(['', 'offset=2']);
  });

  it('gives up on the backfill the server holds open only at the long timeout, not at 15s', async () => {
    jest.useFakeTimers();
    try {
      __http.hang(`POST ${BACKFILL_PATH}`);

      const outcome = httpSettingsPort.backfillFeaturedArtists().then(
        () => 'resolved',
        (error: unknown) => error,
      );
      await jest.advanceTimersByTimeAsync(REQUEST_TIMEOUT_MS + 1);
      expect(__http.last().signal.aborted).toBe(false);

      await jest.advanceTimersByTimeAsync(
        LONG_REQUEST_TIMEOUT_MS - REQUEST_TIMEOUT_MS - ELAPSED_PLUS_GUARD_MS,
      );
      expect(__http.last().signal.aborted).toBe(false);

      await jest.advanceTimersByTimeAsync(1);
      const error = await outcome;

      expect(error).toBeInstanceOf(NetworkError);
      expect(instanceOrFail(error, NetworkError).failure).toBe('timeout');
      expect(__http.last().signal.aborted).toBe(true);
      expect(__http.countFor(`POST ${BACKFILL_PATH}`)).toBe(1);
    } finally {
      jest.useRealTimers();
    }
  });
});

describe('useBackfillFeatured on the HTTP port the composition root provides', () => {
  function startBackfill() {
    const hook = renderHook(() => useBackfillFeatured(retryOptionsWithJitter()), {
      wrapper: makeWrapper(new QueryClient()),
    });
    act(() => {
      hook.result.current.mutate();
    });
    return hook;
  }

  it('reports zero counts after one POST when the library has nothing to scan', async () => {
    __http.replyOnce(`POST ${BACKFILL_PATH}`, {
      json: { scanned: 0, updated: 0, truncated: false, next_offset: 0 },
    });

    const hook = startBackfill();

    await waitFor(() => expect(hook.result.current.isSuccess).toBe(true));
    expect(hook.result.current.data).toMatchObject({ scanned: 0, updated: 0, truncated: false });
    expect(__http.countFor(`POST ${BACKFILL_PATH}`)).toBe(1);
    hook.unmount();
  });

  it('fails with the server error when a later page is refused, without data', async () => {
    __http.replyOnce(`POST ${BACKFILL_PATH}`, {
      json: { scanned: 2, updated: 2, truncated: true, next_offset: 2 },
    });
    __http.replyOnce(`POST ${BACKFILL_PATH}`, {
      status: 400,
      json: { error: { code: 'bad_request', message: 'bad offset' } },
    });

    const hook = startBackfill();

    await waitFor(() => expect(hook.result.current.isError).toBe(true));
    expect(hook.result.current.error).toBeInstanceOf(ApiError);
    expect(instanceOrFail(hook.result.current.error, ApiError).status).toBe(BAD_REQUEST_STATUS);
    expect(hook.result.current.data).toBeUndefined();
    const backfillQueries = __http.requests
      .filter((r: RecordedRequest) => r.path === BACKFILL_PATH)
      .map((r: RecordedRequest) => r.query);
    expect(backfillQueries).toEqual(['', 'offset=2']);
    hook.unmount();
  });
});

describe('useSettingsPort', () => {
  function providing(port: SettingsPort) {
    return function Wrapper({ children }: WrapperProps) {
      return SettingsProvider({
        port,
        clearHistory: idleClearHistory,
        downloads: settingsPinned,
        children,
      });
    };
  }

  it('throws when no provider is mounted', () => {
    expect(() => renderHook(() => useSettingsPort())).toThrow('no settings port provided');
  });

  it('returns the port a provider supplies', () => {
    const port = createMemorySettingsPort();

    const { result } = renderHook(() => useSettingsPort(), { wrapper: providing(port) });

    expect(result.current).toBe(port);
  });

  it('returns the innermost port when providers nest', () => {
    const outer = createMemorySettingsPort();
    const inner = createMemorySettingsPort();
    function Nested({ children }: WrapperProps) {
      return SettingsProvider({
        port: outer,
        clearHistory: idleClearHistory,
        downloads: settingsPinned,
        children: SettingsProvider({
          port: inner,
          clearHistory: idleClearHistory,
          downloads: settingsPinned,
          children,
        }),
      });
    }

    const { result } = renderHook(() => useSettingsPort(), { wrapper: Nested });

    expect(result.current).toBe(inner);
  });
});
