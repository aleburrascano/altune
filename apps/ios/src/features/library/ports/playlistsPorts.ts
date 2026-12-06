import type {
  AddTracksToPlaylistRequest,
  AddTracksToPlaylistResponse,
  CreatePlaylistRequest,
  ListPlaylistsResponse,
  PlaylistDetailResponse,
  PlaylistId,
  PlaylistResponse,
  RemoveTracksFromPlaylistRequest,
  RemoveTracksFromPlaylistResponse,
} from '@shared/catalog';

interface PlaylistPage {
  limit?: number;
  offset?: number;
  sort?: 'recent' | 'az';
}

export interface PlaylistsPort {
  getPlaylists: (page?: PlaylistPage, signal?: AbortSignal) => Promise<ListPlaylistsResponse>;
  getPlaylist: (id: PlaylistId, signal?: AbortSignal) => Promise<PlaylistDetailResponse>;
  createPlaylist: (
    body: CreatePlaylistRequest,
    idempotencyKey: string,
  ) => Promise<PlaylistResponse>;
  renamePlaylist: (id: PlaylistId, name: string) => Promise<PlaylistResponse>;
  deletePlaylist: (id: PlaylistId) => Promise<void>;
  addTracksToPlaylist: (
    playlistId: PlaylistId,
    body: AddTracksToPlaylistRequest,
  ) => Promise<AddTracksToPlaylistResponse>;
  removeTracksFromPlaylist: (
    playlistId: PlaylistId,
    body: RemoveTracksFromPlaylistRequest,
  ) => Promise<RemoveTracksFromPlaylistResponse>;
}
