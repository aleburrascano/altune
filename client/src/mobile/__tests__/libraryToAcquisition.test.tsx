import type { PropsWithChildren } from 'react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { act, renderHook, waitFor } from '@testing-library/react-native';

import { asTrackId } from '@shared/catalog';
import { useAppMutation } from '@shared/query';
import { libraryAcquisition } from '@/mobile/bridges/libraryToAcquisition';
import { callArg } from '@testing/typedDoubles';
import { createMemoryAcquisitionPort } from '@testing/fakes/acquisition/inMemoryAcquisitionPort';
import {
  testAcquisition,
  testLibraryAcquisition,
} from '@testing/fakes/acquisition/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/acquisition/TestAcquisitionProvider';
import { signInTestUser } from '@testing/signInTestUser';
import { testLifecycle } from '@testing/testServices';

const TRACK = asTrackId('t1');
const READY = { acquisitionStatus: 'ready', failureMessage: null } as const;

beforeEach(async () => {
  testAcquisition.trackStatus.getState().reset();
  testAcquisition.downloads.getState().reset();
  await signInTestUser();
});

describe('the library bridge to acquisition', () => {
  it('reads, patches and removes a track status at call time', () => {
    testLibraryAcquisition.patchStatus(TRACK, READY);
    expect(testLibraryAcquisition.statusAtCallTime(TRACK)).toEqual(READY);

    testLibraryAcquisition.removeStatus(TRACK);

    expect(testLibraryAcquisition.statusAtCallTime(TRACK)).toBeUndefined();
  });

  it('words a running download and says nothing for a failed one', () => {
    expect(testLibraryAcquisition.downloadLabelOf(TRACK)).toBeUndefined();

    testAcquisition.downloads.getState().start(TRACK);
    expect(testLibraryAcquisition.downloadLabelOf(TRACK)).toBe('Finding source…');

    testAcquisition.downloads.getState().progress(TRACK, 'failed');
    expect(testLibraryAcquisition.downloadLabelOf(TRACK)).toBeUndefined();
  });

  it('tells a subscriber when a download changes', () => {
    const listener = jest.fn();
    const unsubscribe = testLibraryAcquisition.subscribeDownloads(listener);

    testAcquisition.downloads.getState().start(TRACK);
    expect(listener).toHaveBeenCalled();

    unsubscribe();
  });

  it('hands onError the classified failure of a retry the server refused', async () => {
    const memory = createMemoryAcquisitionPort({ trackIds: [] });
    const onError = jest.fn();
    const client = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
    function Wrapper({ children }: PropsWithChildren) {
      return (
        <QueryClientProvider client={client}>
          <TestAcquisitionProvider>{children}</TestAcquisitionProvider>
        </QueryClientProvider>
      );
    }
    const slot = libraryAcquisition(testAcquisition, memory.port, testLifecycle);
    const { result } = renderHook(
      () =>
        useAppMutation(
          slot.retryMutation({
            action: 'library.retry',
            entryPoint: 'library_row',
            mutationKey: ['retry-test'],
            onMutate: () => ({}),
            onError,
          }),
        ),
      { wrapper: Wrapper },
    );

    act(() => result.current.mutate(TRACK));

    await waitFor(() => expect(onError).toHaveBeenCalledTimes(1));
    expect(callArg(onError, 0, 0)).toMatchObject({ kind: 'not-found', status: 404 });
  });
});
