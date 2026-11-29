import type { PropsWithChildren } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import { asTrackId } from '@shared/catalog';
import { createMemoryAcquisitionPort } from '@testing/fakes/acquisition/inMemoryAcquisitionPort';
import { testAcquisition, testDetailAcquisition } from '@testing/fakes/acquisition/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/acquisition/TestAcquisitionProvider';
import { signInTestUser } from '@testing/signInTestUser';

const TRACK = asTrackId('t1');
const PENDING = { acquisitionStatus: 'pending', failureMessage: null } as const;

beforeEach(async () => {
  testAcquisition.trackStatus.getState().reset();
  testAcquisition.downloads.getState().reset();
  await signInTestUser();
});

function retryWrapper(port: ReturnType<typeof createMemoryAcquisitionPort>['port']) {
  const client = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  return function Wrapper({ children }: PropsWithChildren) {
    return (
      <QueryClientProvider client={client}>
        <TestAcquisitionProvider port={port}>{children}</TestAcquisitionProvider>
      </QueryClientProvider>
    );
  };
}

describe('the detail bridge to acquisition', () => {
  it('reads back a status the detail screen patched, at call time and in a hook', () => {
    testDetailAcquisition.patchStatus(TRACK, PENDING, 'optimistic');

    expect(testDetailAcquisition.statusAtCallTime(TRACK)).toEqual(PENDING);
    const { result } = renderHook(() => testDetailAcquisition.useTrackStatus(TRACK), {
      wrapper: TestAcquisitionProvider,
    });
    expect(result.current).toEqual(PENDING);
  });

  it('follows an identity to its track and forgets the status on removal', () => {
    testDetailAcquisition.patchStatus(TRACK, PENDING);
    testDetailAcquisition.linkIdentity('song:artist', TRACK);
    expect(testDetailAcquisition.trackIdAtCallTime('song:artist')).toBe(TRACK);

    testDetailAcquisition.removeStatus(TRACK);

    expect(testDetailAcquisition.statusAtCallTime(TRACK)).toBeUndefined();
  });

  it('keeps the title of a saved track for the download bar', () => {
    testDetailAcquisition.rememberDownloadMeta(TRACK, {
      title: 'Song',
      artist: 'Artist',
      artworkUrl: null,
    });
    testAcquisition.downloads.getState().start(TRACK);

    expect(testAcquisition.downloads.getState().entries['t1']?.title).toBe('Song');
  });

  it('retries through the acquisition port', async () => {
    const memory = createMemoryAcquisitionPort({ trackIds: ['t1'] });
    const { result } = renderHook(
      () =>
        testDetailAcquisition.useRetry({
          action: 'detail.retry',
          entryPoint: 'detail',
          onMutate: () => ({}),
          onError: jest.fn(),
        }),
      { wrapper: retryWrapper(memory.port) },
    );

    act(() => result.current.mutate(TRACK));

    await waitFor(() => expect(memory.retried).toEqual(['t1']));
  });

  it('hands onError the message and whether the failure is worth retrying', async () => {
    const memory = createMemoryAcquisitionPort({ trackIds: [] });
    const onError = jest.fn();
    const { result } = renderHook(
      () =>
        testDetailAcquisition.useRetry({
          action: 'detail.retry',
          entryPoint: 'detail',
          onMutate: () => ({}),
          onError,
        }),
      { wrapper: retryWrapper(memory.port) },
    );

    act(() => result.current.mutate(TRACK));

    await waitFor(() => expect(onError).toHaveBeenCalledTimes(1));
    expect(onError.mock.calls[0]?.[0]).toMatchObject({
      message: 'track not found',
      retryable: false,
    });
  });
});
