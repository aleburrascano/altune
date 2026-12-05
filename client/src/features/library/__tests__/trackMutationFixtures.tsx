import { TestPlaybackPorts } from '@testing/fakes/playback/TestPlaybackPorts';
import {
  type ListTracksResponse,
  type TrackResponse,
  type PlaylistDetailResponse,
  type TrackStatus,
  asPlaylistId,
  asTrackId,
} from '@shared/catalog';
import { libraryAcquisitionOn, testAcquisition } from '@testing/fakes/download/testAcquisition';
import { TestAcquisitionProvider } from '@testing/fakes/download/TestAcquisitionProvider';
import React from 'react';
import {
  QueryClient,
  QueryClientProvider,
  type InfiniteData,
  type InvalidateOptions,
  type InvalidateQueryFilters,
  type QueryKey,
} from '@tanstack/react-query';
import {
  createMemoryAcquisitionPort,
  type MemoryAcquisitionPort,
} from '@testing/fakes/download/inMemoryAcquisitionPort';
import { libraryKeys, playlistKeys } from '@shared/query';
import { runSignOutCleanups, TestServices } from '@testing/testServices';
import { LibraryProvider } from '@features/library/view/LibraryProvider';
import { createMemoryLibraryPort } from '@testing/fakes/library/inMemoryLibraryPort';
import { recordingDialogs } from '@features/library/__tests__/recordingDialogs';
import type { LibraryPort } from '@features/library/ports/ports';
import {
  listTracksResponseFactory,
  playlistDetailResponseFactory,
  trackResponseFactory,
} from '@testing/factories';
import { libraryPlaylists } from '@testing/fakes/mobile/playlistBridges';
import { libraryPinned } from '@testing/fakes/offline/testOffline';

type AcquisitionPort = MemoryAcquisitionPort['port'];

export function track(id: string, overrides: Partial<TrackResponse> = {}): TrackResponse {
  return trackResponseFactory.build({
    id: asTrackId(id),
    title: `Track ${id}`,
    artist: 'An Artist',
    album: null,
    duration_seconds: 180,
    added_at: '2024-01-01T00:00:00Z',
    artwork_url: null,
    year: null,
    genre: null,
    track_number: null,
    album_artist: null,
    isrc: null,
    ...overrides,
  });
}

export function page(items: TrackResponse[], total = items.length): ListTracksResponse {
  return listTracksResponseFactory.build({ items, total, limit: 20 });
}

export function playlist(tracks: TrackResponse[]): PlaylistDetailResponse {
  return playlistDetailResponseFactory.build({
    id: asPlaylistId('pl1'),
    name: 'Road Trip',
    created_at: '2024-01-01T00:00:00Z',
    updated_at: '2024-01-01T00:00:00Z',
    tracks,
  });
}

export const TRACKS_KEY = libraryKeys.tracks('', 'added');

class RecordingQueryClient extends QueryClient {
  readonly invalidated: (QueryKey | undefined)[] = [];

  override invalidateQueries<TTaggedQueryKey extends QueryKey = QueryKey>(
    filters?: InvalidateQueryFilters<TTaggedQueryKey>,
    options?: InvalidateOptions,
  ): Promise<void> {
    this.invalidated.push(filters?.queryKey);
    return super.invalidateQueries(filters, options);
  }
}
export const PLAYLIST_KEY = playlistKeys.detail(asPlaylistId('pl1'));

export interface PortOverrides {
  library?: Partial<LibraryPort>;
  acquisition?: Partial<AcquisitionPort>;
}

interface WrapperProps {
  children: React.ReactNode;
}

export function setup({ library, acquisition }: PortOverrides = {}) {
  const queryClient = new RecordingQueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  });
  const dialogs = recordingDialogs();
  const libraryPort: LibraryPort = {
    ...createMemoryLibraryPort({
      showFailure: dialogs.showFailure,
      confirmDestructive: dialogs.confirmDestructive,
    }),
    ...library,
  };
  const acquisitionPort: AcquisitionPort = {
    ...createMemoryAcquisitionPort().port,
    ...acquisition,
  };
  function Wrapper({ children }: WrapperProps) {
    return (
      <TestServices>
        <QueryClientProvider client={queryClient}>
          <TestPlaybackPorts>
            <LibraryProvider
              acquisition={libraryAcquisitionOn(acquisitionPort)}
              playlists={libraryPlaylists()}
              offline={libraryPinned}
              port={libraryPort}
            >
              <TestAcquisitionProvider>{children}</TestAcquisitionProvider>
            </LibraryProvider>
          </TestPlaybackPorts>
        </QueryClientProvider>
      </TestServices>
    );
  }
  return { queryClient, wrapper: Wrapper, dialogs };
}

export function pagedIds(queryClient: QueryClient): string[] {
  const data = queryClient.getQueryData<InfiniteData<ListTracksResponse>>(TRACKS_KEY)!;
  return data.pages.flatMap((p) => p.items.map((t) => t.id));
}

interface Deferred {
  promise: Promise<void>;
  resolve: () => void;
  reject: (e: Error) => void;
}

export function deferred(): Deferred {
  let resolve!: () => void;
  let reject!: (e: Error) => void;
  const promise = new Promise<void>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

export const READY: TrackStatus = { acquisitionStatus: 'ready', failureMessage: null };

export function libraryOf(tracks: TrackResponse[]): InfiniteData<ListTracksResponse> {
  return {
    pages: [listTracksResponseFactory.build({ items: tracks, limit: 20 })],
    pageParams: [0],
  };
}

export function signOutThenLoadUserB(queryClient: QueryClient, userBTracks: TrackResponse[]): void {
  runSignOutCleanups();
  queryClient.clear();
  testAcquisition.trackStatus.getState().reset();
  queryClient.setQueryData(TRACKS_KEY, libraryOf(userBTracks));
  testAcquisition.trackStatus.getState().patch(asTrackId('b1'), READY);
}

export function userBLibrary(
  queryClient: QueryClient,
): InfiniteData<ListTracksResponse> | undefined {
  return queryClient.getQueryData<InfiniteData<ListTracksResponse>>(TRACKS_KEY);
}
