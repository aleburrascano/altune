import {
  createContext,
  use,
  useMemo,
  type ComponentType,
  type ReactElement,
  type ReactNode,
} from 'react';

import type { PlaybackState, PlaylistId, TrackId } from '@shared/catalog';
import type { LibraryAcquisition } from '@features/library/core/acquisitionSlot';
import type { LibraryOfflineSlot } from '@features/library/core/offlineTypes';
import type { LibraryQueue, LibraryQueueControls } from '@features/library/core/queueTypes';
import type { LibraryPort } from '@features/library/ports/ports';

interface MutateOptions {
  onSuccess?: () => void;
  onSettled?: () => void;
}

interface PlaylistMutation<Variables> {
  mutate: (variables: Variables, options?: MutateOptions) => void;
  isPending: boolean;
}

interface AddTracksVariables {
  playlistId: PlaylistId;
  trackIds: TrackId[];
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
  useCreatePlaylist: () => PlaylistMutation<string>;
  useRenamePlaylist: (playlistId: PlaylistId) => PlaylistMutation<string>;
  useDeletePlaylist: (playlistId: PlaylistId) => PlaylistMutation<void>;
  useAddTracksToPlaylist: () => PlaylistMutation<AddTracksVariables>;
  useRemoveTracksFromPlaylist: (playlistId: PlaylistId) => PlaylistMutation<TrackId[]>;
  CreatePlaylistModal: ComponentType<CreatePlaylistModalProps>;
  AddToPlaylistSheet: ComponentType<AddToPlaylistSheetProps>;
}

export interface LibraryPlayer {
  usePlayback: () => PlaybackState;
}

type LibraryDeps = {
  port: LibraryPort;
  playlists: LibraryPlaylists;
  offline: LibraryOfflineSlot;
  acquisition: LibraryAcquisition;
  player: LibraryPlayer;
  queue: LibraryQueue;
};

const LibraryContext = createContext<LibraryDeps | null>(null);

interface LibraryProviderProps extends LibraryDeps {
  children: ReactNode;
}

export function LibraryProvider({
  port,
  playlists,
  offline,
  acquisition,
  player,
  queue,
  children,
}: LibraryProviderProps): ReactElement {
  const deps = useMemo(
    () => ({ port, playlists, offline, acquisition, player, queue }),
    [port, playlists, offline, acquisition, player, queue],
  );
  return <LibraryContext.Provider value={deps}>{children}</LibraryContext.Provider>;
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
  return useLibraryDeps().player.usePlayback();
}

export function useLibraryQueuePlayback(): LibraryQueueControls {
  return useLibraryDeps().queue.useQueuePlayback();
}

export function useLibraryOfflineSlot(): LibraryOfflineSlot {
  return useLibraryDeps().offline;
}
