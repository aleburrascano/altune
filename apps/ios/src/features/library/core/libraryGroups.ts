import type { WireSchemas } from '@shared/wire';

export type LibrarySort = 'recent' | 'az' | 'year';

export interface LibraryQuery {
  q?: string;
  sort?: LibrarySort;
  limit?: number;
  offset?: number;
}

export type ArtistGroup = WireSchemas['ArtistGroupDTO'];

export type AlbumGroup = WireSchemas['AlbumGroupDTO'];

interface GroupsPage<Group> {
  items: readonly Group[];
  total: number;
}

export type AlbumsPage = GroupsPage<AlbumGroup>;

export type ArtistsPage = GroupsPage<ArtistGroup>;
