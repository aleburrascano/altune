import { act, renderHook, waitFor } from '@testing-library/react-native';
import { parseJson, recordedRequests } from '@testing/typedDoubles';

import { createElement, type ReactElement, type ReactNode } from 'react';

import { DetailHandoffProvider } from '@features/search/view/detail/useHandoff';
import { useReportWrongAlbum } from '@features/search/view/useReportWrongAlbum';
import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import { signInTestUser } from '@testing/queryHarness';
import { flushPromises } from '@testing/flushPromises';
import { TestServices } from '@testing/test/services';
import { EVENT_ROUTES, isEventPath } from '@testing/eventRoutes';

const { __http } = require('@testing/doubles/fetch.js');

const EVENTS = EVENT_ROUTES;

function postedEvents(): Record<string, unknown>[] {
  return recordedRequests<{ method: string; path: string; body: string }>()
    .filter((request) => request.method === 'POST' && isEventPath(request.path))
    .map((request) => parseJson<Record<string, unknown>>(request.body));
}

interface WrapperProps {
  children: ReactNode;
}

function withHandoff(searchId: string | null) {
  return function Wrapper({ children }: WrapperProps): ReactElement {
    return createElement(
      TestServices,
      null,
      createElement(
        DetailHandoffProvider,
        { value: { tapped: resultFixture(), searchId } },
        children,
      ),
    );
  };
}

function resultFixture(overrides: Partial<DiscoveryResult> = {}): DiscoveryResult {
  const defaults = discoveryResultFactory.build({
    kind: 'album',
    title: 'The Title',
    subtitle: 'The Artist',
    image_url: null,
    confidence: 'high',
    result_signature: 'sig',
    sources: [{ provider: 'spotify', external_id: 'ext-1', url: 'https://x' }],
    extras: { album: 'Wrong Album' },
  });
  return { ...defaults, ...overrides };
}

beforeEach(async () => {
  await signInTestUser();
  __http.replyAll({ status: 204 });
});

describe('useReportWrongAlbum guards against double submits', () => {
  it('enqueues only one report when the action fires twice synchronously', async () => {
    const { result } = renderHook(() => useReportWrongAlbum(resultFixture()), {
      wrapper: withHandoff('search-1'),
    });

    act(() => {
      result.current.report();
      result.current.report();
    });

    await waitFor(() => expect(__http.countFor(EVENTS)).toBe(1));
    await act(async () => {
      await flushPromises();
    });
    expect(__http.countFor(EVENTS)).toBe(1);
  });

  it('enqueues a wrong_album event with the result identity', async () => {
    const { result } = renderHook(() => useReportWrongAlbum(resultFixture()), {
      wrapper: withHandoff('search-1'),
    });

    act(() => {
      result.current.report();
    });

    await waitFor(() => expect(postedEvents()).toHaveLength(1));
    expect(postedEvents()[0]).toMatchObject({
      type: 'wrong_album',
      search_id: 'search-1',
      payload: {
        kind: 'album',
        title: 'The Title',
        subtitle: 'The Artist',
        album: 'Wrong Album',
        result_signature: 'sig',
      },
    });
  });
});

describe('useReportWrongAlbum reports the album it was shown', () => {
  it('reports an empty album tag as no album rather than as an empty name', async () => {
    const { result } = renderHook(
      () => useReportWrongAlbum(resultFixture({ extras: { album: '' } })),
      { wrapper: withHandoff('search-1') },
    );

    act(() => {
      result.current.report();
    });

    await waitFor(() => expect(postedEvents()).toHaveLength(1));
    expect(postedEvents()[0]).toMatchObject({ payload: { album: null } });
  });
});
