import type { ReactNode } from 'react';
import { presentOrFail, recordedRequests } from '@testing/typedDoubles';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';
import { asTrackId } from '@shared/catalog';

import { useAppMutation } from '@shared/query';
import { retryAcquisitionMutation } from '@features/download/core/retryMutation';
import { acquisitionWrapper, freshAcquisition } from '@features/download/__tests__/fakes';
import type { AcquisitionFailure } from '@features/download/core/errors';
import { createMemoryAcquisitionPort } from '@testing/fakes/download/inMemoryAcquisitionPort';
import { signInTestUser } from '@testing/signInTestUser';
import { testLifecycle, TestServices } from '@testing/test/services';
const { __http } = require('@testing/doubles/fetch.js');

const NOT_FOUND_STATUS = 404;

interface WrapperProps {
  children: ReactNode;
}

function renderRetry(trackIds: readonly string[]) {
  const memory = createMemoryAcquisitionPort({ trackIds });
  const onError = jest.fn<void, [AcquisitionFailure]>();
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const acquisition = freshAcquisition();
  const AcquisitionWrapper = acquisitionWrapper(acquisition);
  function wrapper({ children }: WrapperProps) {
    return (
      <TestServices>
        <QueryClientProvider client={queryClient}>
          <AcquisitionWrapper>{children}</AcquisitionWrapper>
        </QueryClientProvider>
      </TestServices>
    );
  }
  const hook = renderHook(
    () =>
      useAppMutation(
        retryAcquisitionMutation(testLifecycle, memory.port, acquisition.telemetry, {
          action: 'retry',
          entryPoint: undefined,
          onMutate: () => ({}),
          onError,
        }),
      ),
    { wrapper },
  );
  return { ...hook, memory, onError };
}

beforeEach(async () => {
  __http.reset();
  await signInTestUser();
  __http.replyAll({ status: 202 });
});

function retryRequests(): unknown[] {
  return recordedRequests<{ path: string }>().filter((request) => request.path.endsWith('/retry'));
}

describe('useRetryAcquisition over the AcquisitionPort', () => {
  it('records the retry on the fake without any retry request', async () => {
    const { result, memory } = renderRetry(['t1']);

    await act(async () => {
      await result.current.mutateAsync(asTrackId('t1'));
    });

    expect(memory.retried).toEqual(['t1']);
    expect(retryRequests()).toEqual([]);
  });

  it('reaches onError with a 404 when the track is not seeded', async () => {
    const { result, memory, onError } = renderRetry([]);

    act(() => {
      result.current.mutate(asTrackId('t1'));
    });

    await waitFor(() => expect(onError).toHaveBeenCalledTimes(1));
    const failure = presentOrFail(onError.mock.calls[0]?.[0]);
    expect(failure.kind).toBe('not-found');
    expect(failure.status).toBe(NOT_FOUND_STATUS);
    expect(memory.retried).toEqual([]);
  });
});
