import type { PropsWithChildren } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import { asTrackId } from '@shared/catalog';
import { useAppMutation } from '@shared/query';
import { detailAcquisition } from '@/mobile/bridges/searchToDownload';
import { callArg } from '@testing/typedDoubles';
import { createMemoryAcquisitionPort } from '@testing/fakes/download/inMemoryAcquisitionPort';
import { testAcquisition, testDetailAcquisition } from '@testing/fakes/download/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/download/TestAcquisitionProvider';
import { signInTestUser } from '@testing/signInTestUser';
import { testLifecycle } from '@testing/test/services';

const TRACK = asTrackId('t1');
const PENDING = { acquisitionStatus: 'pending', failureMessage: null } as const;

beforeEach(async () => {
  testAcquisition.trackStatus.getState().reset();
  testAcquisition.downloads.getState().reset();
  await signInTestUser();
});

function retryWrapper() {
  const client = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  return function Wrapper({ children }: PropsWithChildren) {
    return (
      <QueryClientProvider client={client}>
        <TestAcquisitionProvider>{children}</TestAcquisitionProvider>
      </QueryClientProvider>
    );
  };
}

describe('the detail bridge to acquisition', () => {
  it('reads back a status the detail screen patched, at call time', () => {
    testDetailAcquisition.patchStatus(TRACK, PENDING, 'optimistic');

    expect(testDetailAcquisition.statusAtCallTime(TRACK)).toEqual(PENDING);
  });

  it('tells a subscriber when a status changes and stops after it unsubscribes', () => {
    const listener = jest.fn();
    const unsubscribe = testDetailAcquisition.subscribeStatuses(listener);

    testDetailAcquisition.patchStatus(TRACK, PENDING);
    expect(listener).toHaveBeenCalledTimes(1);

    unsubscribe();
    testDetailAcquisition.removeStatus(TRACK);
    expect(listener).toHaveBeenCalledTimes(1);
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
    const slot = detailAcquisition(testAcquisition, memory.port, testLifecycle);
    const { result } = renderHook(
      () =>
        useAppMutation(
          slot.retryMutation({
            action: 'search.detail.retry',
            entryPoint: 'detail',
            onMutate: () => ({}),
            onError: jest.fn(),
          }),
        ),
      { wrapper: retryWrapper() },
    );

    act(() => result.current.mutate(TRACK));

    await waitFor(() => expect(memory.retried).toEqual(['t1']));
  });

  it('hands onError the message and whether the failure is worth retrying', async () => {
    const memory = createMemoryAcquisitionPort({ trackIds: [] });
    const onError = jest.fn();
    const slot = detailAcquisition(testAcquisition, memory.port, testLifecycle);
    const { result } = renderHook(
      () =>
        useAppMutation(
          slot.retryMutation({
            action: 'search.detail.retry',
            entryPoint: 'detail',
            onMutate: () => ({}),
            onError,
          }),
        ),
      { wrapper: retryWrapper() },
    );

    act(() => result.current.mutate(TRACK));

    await waitFor(() => expect(onError).toHaveBeenCalledTimes(1));
    expect(callArg(onError, 0, 0)).toMatchObject({
      message: 'track not found',
      retryable: false,
    });
  });
});
