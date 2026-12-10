import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { recordedRequests } from '@testing/typedDoubles';
import { renderHook, waitFor } from '@testing-library/react-native';
import type { ReactNode } from 'react';
import { signInTestUser } from '@testing/signInTestUser';
import { useLibraryAlbums, useLibraryArtists } from '@features/library/view/library/useGroups';
import { useLibraryTracks } from '@features/library/view/library/useTracks';
import { HttpLibraryPorts } from '@features/library/__tests__/HttpLibraryPorts';
const { __http } = require('@testing/doubles/fetch.js');

interface WrapperProps {
  children: ReactNode;
}

interface QueryProps {
  q: string;
}

let client: QueryClient;
function wrapper({ children }: WrapperProps) {
  return (
    <QueryClientProvider client={client}>
      <HttpLibraryPorts>{children}</HttpLibraryPorts>
    </QueryClientProvider>
  );
}

beforeEach(async () => {
  await signInTestUser();
  client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
});

afterEach(() => client.clear());

interface RecordedRequest {
  query: string;
  signal: AbortSignal;
}

function requestFor(q: string): RecordedRequest | undefined {
  return recordedRequests<RecordedRequest>().find(
    (r) => new URLSearchParams(r.query).get('q') === q,
  );
}

describe.each([
  ['tracks', 'GET /v1/tracks', useLibraryTracks],
  ['albums', 'GET /v1/library/albums', useLibraryAlbums],
  ['artists', 'GET /v1/library/artists', useLibraryArtists],
] as const)('useLibrary %s, superseded search requests', (_name, spec, useHook) => {
  it('aborts the in-flight request for the old query once the query changes', async () => {
    __http.hang(spec);
    const { rerender, unmount } = renderHook(({ q }: QueryProps) => useHook(q, 'recent', true), {
      wrapper,
      initialProps: { q: 'da' },
    });
    await waitFor(() => expect(requestFor('da')?.signal.aborted).toBe(false));

    rerender({ q: 'daft' });
    await waitFor(() => expect(requestFor('daft')?.signal.aborted).toBe(false));

    expect(requestFor('da')?.signal.aborted).toBe(true);
    expect(requestFor('daft')?.signal.aborted).toBe(false);
    unmount();
  });
});
