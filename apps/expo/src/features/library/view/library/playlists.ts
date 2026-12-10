import type { ComponentType } from 'react';
import type { QueryClient } from '@tanstack/react-query';

import type {
  AddTracksToPlaylistResponse,
  PlaylistId,
  PlaylistResponse,
  RemoveTracksFromPlaylistResponse,
  TrackId,
} from '@shared/catalog';
import type { AppMutationOptions, OptimisticMutationOptions } from '@shared/query';
import type { SessionFenced } from '@shared/session';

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
