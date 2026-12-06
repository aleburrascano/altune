import { createContext, use, type ComponentType, type ReactElement, type ReactNode } from 'react';

import type { QueryClient } from '@tanstack/react-query';

import type {
  AddTracksToPlaylistResponse,
  PlaybackState,
  PlaylistId,
  PlaylistResponse,
  RemoveTracksFromPlaylistResponse,
  TrackId,
} from '@shared/catalog';
import type { AppMutationOptions, OptimisticMutationOptions } from '@shared/query';
import type { SessionFenced } from '@shared/session';
import type { LibraryAcquisition } from '@features/library/core/acquisitionSlot';
import type { LibraryOfflineSlot } from '@features/library/core/offlineTypes';
import type { LibraryQueueControls } from '@features/library/core/queueTypes';
import type { LibraryPort } from '@features/library/ports/ports';

interface MutateOptions {
  onSuccess?: () => void;
  onSettled?: () => void;
}

export interface PlaylistMutation<Variables> {
  mutate: (variables: Variables, options?: MutateOptions) => void;
  isPending: boolean;
}

interface AddTracksVariables {
  playlistId: PlaylistId;
  trackIds: readonly TrackId[];
}

interface PlaylistList {
  items: readonly PlaylistResponse[];
}
interface PlaylistDetail {
  name: string;
  tracks: readonly { id: TrackId }[];
}
type Fenced = SessionFenced<Record<string, never>>;

export interface CreateKey {
  keyFor: (identity: string) => string;
  settle: () => void;
}

interface CreatePlaylistModalProps {
  visible: boolean;
  onClose: () => void;
  onCreate: (name: string) => void;
  loading?: boolean;
}

interface AddToPlaylistSheetProps {
  visible: boolean;
  label: string;
  resolveTrackIds: () => Promise<TrackId[]>;
  onClose: () => void;
}

export interface LibraryPlaylists {
  createAttemptKeys: () => CreateKey;
  createMutation: (keys: CreateKey) => AppMutationOptions<PlaylistResponse, Error, string, Fenced>;
  renameMutation: (
    playlistId: PlaylistId,
  ) => OptimisticMutationOptions<PlaylistResponse, string, PlaylistDetail>;
  deleteMutation: (playlistId: PlaylistId) => AppMutationOptions<void, Error, void, Fenced>;
  addTracksMutation: (
    queryClient: QueryClient,
  ) => OptimisticMutationOptions<AddTracksToPlaylistResponse, AddTracksVariables, PlaylistList>;
  removeTracksMutation: (
    playlistId: PlaylistId,
  ) => OptimisticMutationOptions<
    RemoveTracksFromPlaylistResponse,
    readonly TrackId[],
    PlaylistDetail
  >;
  CreatePlaylistModal: ComponentType<CreatePlaylistModalProps>;
  AddToPlaylistSheet: ComponentType<AddToPlaylistSheetProps>;
}

interface LibraryDeps {
  port: LibraryPort;
  playlists: LibraryPlaylists;
  offline: LibraryOfflineSlot;
  acquisition: LibraryAcquisition;
}

const LibraryContext = createContext<LibraryDeps | null>(null);
const LibraryPlaybackContext = createContext<PlaybackState | null>(null);
const LibraryQueueContext = createContext<LibraryQueueControls | null>(null);

interface LibraryProviderProps extends LibraryDeps {
  children: ReactNode;
}

export function LibraryProvider({
  port,
  playlists,
  offline,
  acquisition,
  children,
}: LibraryProviderProps): ReactElement {
  const deps = { port, playlists, offline, acquisition };
  return <LibraryContext.Provider value={deps}>{children}</LibraryContext.Provider>;
}

interface LibraryPlaybackProviderProps {
  playback: PlaybackState;
  queue: LibraryQueueControls;
  children: ReactNode;
}

export function LibraryPlaybackProvider({
  playback,
  queue,
  children,
}: LibraryPlaybackProviderProps): ReactElement {
  return (
    <LibraryPlaybackContext.Provider value={playback}>
      <LibraryQueueContext.Provider value={queue}>{children}</LibraryQueueContext.Provider>
    </LibraryPlaybackContext.Provider>
  );
}

function useLibraryDeps(): LibraryDeps {
  const deps = use(LibraryContext);
  if (deps === null) throw new Error('no library port provided: mount LibraryProvider');
  return deps;
}

export function useLibraryPort(): LibraryPort {
  return useLibraryDeps().port;
}

export function useLibraryPlaylists(): LibraryPlaylists {
  return useLibraryDeps().playlists;
}

export function useLibraryAcquisition(): LibraryAcquisition {
  return useLibraryDeps().acquisition;
}

export function useLibraryPlayback(): PlaybackState {
  const playback = use(LibraryPlaybackContext);
  if (playback === null) throw new Error('no library playback provided: mount LibraryProvider');
  return playback;
}

export function useLibraryQueuePlayback(): LibraryQueueControls {
  const queue = use(LibraryQueueContext);
  if (queue === null) throw new Error('no library queue provided: mount LibraryProvider');
  return queue;
}

export function useLibraryOfflineSlot(): LibraryOfflineSlot {
  return useLibraryDeps().offline;
}
