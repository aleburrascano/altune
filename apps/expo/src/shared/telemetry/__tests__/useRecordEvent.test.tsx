import React from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, act, waitFor } from '@testing-library/react-native';

import { useRecordEvent } from '@shared/telemetry';
import { signInTestUser } from '@testing/signInTestUser';
import { TestServices } from '@testing/test/services';

import type { DiscoveryEvent } from '@shared/telemetry';
import { recordLogs, type RecordedLogs } from '@testing/fakes/log/inMemoryLogger';
import { EVENT_ROUTES } from '@testing/eventRoutes';

const TRACKING_FAILED = '[discovery] event tracking failed';

const { __http } = require('@testing/doubles/fetch.js');

interface WrapperProps {
  children: React.ReactNode;
}

function wrapper({ children }: WrapperProps) {
  const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  return (
    <TestServices>
      <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
    </TestServices>
  );
}

let logs: RecordedLogs;

function trackingWarnings(): unknown[][] {
  return logs.warnings.filter(([message]) => message === TRACKING_FAILED);
}

beforeEach(async () => {
  await signInTestUser();
  logs = recordLogs();
});

describe('useRecordEvent(): best-effort discovery event tracking', () => {
  it('forwards the mutated event to recordEvent and resolves to no data on success', async () => {
    __http.reply(EVENT_ROUTES, { status: 202 });
    const event: DiscoveryEvent = { type: 'play', search_id: 'search-1' };
    const { result } = renderHook(() => useRecordEvent(), { wrapper });

    act(() => {
      result.current.mutate(event);
    });

    await waitFor(() => expect(result.current.isSuccess).toBe(true));

    expect(JSON.parse(__http.last().body)).toMatchObject(event);
    expect(result.current.data).toBeUndefined();
    expect(trackingWarnings()).toEqual([]);
  });

  it('warns with the failed-tracking message and the error, and never rethrows to the caller', async () => {
    __http.reply(EVENT_ROUTES, { status: 500, json: { message: 'unreachable' } });
    const { result } = renderHook(() => useRecordEvent(), { wrapper });

    expect(() => {
      act(() => {
        result.current.mutate({ type: 'skip' });
      });
    }).not.toThrow();

    await waitFor(() => expect(result.current.isError).toBe(true));

    expect(trackingWarnings()).toEqual([
      [TRACKING_FAILED, expect.objectContaining({ status: 500 })],
    ]);
  });
});
