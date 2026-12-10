import { TestPlaybackPorts } from '@testing/fakes/playback/PlaybackPorts';
import { testLibraryAcquisition } from '@testing/fakes/download/testAcquisition';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { renderHook, waitFor } from '@testing-library/react-native';
import type { ReactNode } from 'react';
import type { FeaturedArtist } from '@shared/catalog';
import { LibraryProvider } from '@features/library/view/library/Provider';
import { featuredArtistOf, useTracksFeaturing } from '@features/library/view/featuring/useArtist';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import { libraryPlaylists } from '@testing/fakes/mobile/playlistBridges';
import { libraryPinned } from '@testing/fakes/offline/testOffline';

const memory = createMemoryLibraryPort();
const mockListTracksFeaturing = jest.fn(memory.listTracksFeaturing);
const port = { ...memory, listTracksFeaturing: mockListTracksFeaturing };

interface WrapperProps {
  readonly children: ReactNode;
}

function wrapper({ children }: WrapperProps) {
  const client = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return (
    <QueryClientProvider client={client}>
      <TestPlaybackPorts>
        <LibraryProvider
          acquisition={testLibraryAcquisition}
          playlists={libraryPlaylists()}
          offline={libraryPinned}
          port={port}
        >
          {children}
        </LibraryProvider>
      </TestPlaybackPorts>
    </QueryClientProvider>
  );
}

beforeEach(() => {
  mockListTracksFeaturing.mockClear();
});

function parseDeezerIdParam(raw: string | undefined): number | null {
  return featuredArtistOf({ deezer_id: raw }).deezer_id;
}

function parseStringParam(raw: string | readonly string[] | undefined): string | null {
  return featuredArtistOf({ mbid: raw }).mbid;
}

const SMALL_DEEZER_ID = 42;
const LARGE_DEEZER_ID = 3135556;

describe('parseDeezerIdParam', () => {
  it.each([
    ['42', SMALL_DEEZER_ID],
    ['3135556', LARGE_DEEZER_ID],
  ])('parses %p to %p', (raw, expected) => {
    expect(parseDeezerIdParam(raw)).toBe(expected);
  });

  it.each([
    undefined,
    '',
    'abc',
    'NaN',
    '12abc',
    ' ',
    '1.5',
    '-3',
    '1e3',
    'Infinity',
    '9007199254740993',
  ])('returns null for %p', (raw) => {
    expect(parseDeezerIdParam(raw)).toBeNull();
  });
});

describe('parseStringParam', () => {
  it.each([
    ['a', 'a'],
    [['a', 'b'], 'a'],
  ])('reads %p as %p', (raw, expected) => {
    expect(parseStringParam(raw)).toBe(expected);
  });

  it.each([undefined, '', [], ['']])('returns null for %p', (raw) => {
    expect(parseStringParam(raw)).toBeNull();
  });
});

describe('useTracksFeaturing', () => {
  it('never sends a NaN deezer_id when the route param is malformed', async () => {
    const fa: FeaturedArtist = { name: 'Guest', mbid: null, deezer_id: parseDeezerIdParam('abc') };
    renderHook(() => useTracksFeaturing(fa), { wrapper });

    await waitFor(() =>
      expect(mockListTracksFeaturing).toHaveBeenCalledWith(
        {
          name: 'Guest',
          mbid: null,
          deezer_id: null,
        },
        expect.any(AbortSignal),
      ),
    );
  });

  it('drops a non-finite deezer_id instead of querying with it', async () => {
    const fa: FeaturedArtist = { name: 'Guest', mbid: null, deezer_id: Number.NaN };
    renderHook(() => useTracksFeaturing(fa), { wrapper });

    await waitFor(() => expect(mockListTracksFeaturing.mock.calls).toHaveLength(1));
    expect(mockListTracksFeaturing.mock.calls[0]?.[0].deezer_id).toBeNull();
  });

  it('passes a valid deezer_id through', async () => {
    const fa: FeaturedArtist = { name: 'Guest', mbid: null, deezer_id: parseDeezerIdParam('42') };
    renderHook(() => useTracksFeaturing(fa), { wrapper });

    await waitFor(() =>
      expect(mockListTracksFeaturing).toHaveBeenCalledWith(
        {
          name: 'Guest',
          mbid: null,
          deezer_id: 42,
        },
        expect.any(AbortSignal),
      ),
    );
  });
});
