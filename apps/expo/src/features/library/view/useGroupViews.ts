import { createElement } from 'react';
import { findByKey, toAlbumTile, toArtistTile } from '@features/library/core/library/rows';
import type { AlbumGroup, ArtistGroup } from '@features/library/core/library/groups';
import { useLibraryAlbums, useLibraryArtists } from '@features/library/view/library/useGroups';
import {
  type ListPaging,
  type ListRefresh,
  ALBUM_SORT_OPTIONS,
  type SortKey,
  ARTIST_SORT_OPTIONS,
} from '@features/library/core/library/view';
import { type ActiveView } from '@features/library/view/library/ListParts';
import { AlbumsGrid, ArtistsGrid } from '@features/library/view/GroupGrids';

interface AlbumsViewDeps {
  query: string;
  sort: SortKey;
  isActive: boolean;
  onAlbumPress: (album: AlbumGroup) => void;
}

export function useAlbumsView({ query, sort, isActive, onAlbumPress }: AlbumsViewDeps): ActiveView {
  const albumsState = useLibraryAlbums(query, sort, isActive);

  const refresh: ListRefresh = {
    refreshing: albumsState.isRefetching,
    onRefresh: albumsState.refetch,
  };

  const paging: ListPaging = {
    onEndReached: albumsState.onEndReached,
    isFetchingNextPage: albumsState.isFetchingNextPage,
    nextPageFailed: albumsState.nextPageFailed,
    onRetryNextPage: albumsState.onRetryNextPage,
  };

  return {
    count: albumsState.albums.length,
    noun: 'album',
    options: ALBUM_SORT_OPTIONS,
    isLoading: albumsState.isLoading,
    error: albumsState.albums.length === 0 ? albumsState.error : null,
    onRetry: albumsState.refetch,
    content: createElement(AlbumsGrid, {
      albums: albumsState.albums.map(toAlbumTile),
      emptyLabel: 'No albums yet',
      refresh,
      onAlbumPress: (albumKey) => {
        const album = findByKey(albumsState.albums, albumKey);
        if (album !== undefined) onAlbumPress(album);
      },
      paging,
    }),
  };
}

interface ArtistsViewDeps {
  query: string;
  sort: SortKey;
  isActive: boolean;
  onArtistPress: (artist: ArtistGroup) => void;
}

export function useArtistsView({
  query,
  sort,
  isActive,
  onArtistPress,
}: ArtistsViewDeps): ActiveView {
  const artistsState = useLibraryArtists(query, sort, isActive);

  const refresh: ListRefresh = {
    refreshing: artistsState.isRefetching,
    onRefresh: artistsState.refetch,
  };

  const paging: ListPaging = {
    onEndReached: artistsState.onEndReached,
    isFetchingNextPage: artistsState.isFetchingNextPage,
    nextPageFailed: artistsState.nextPageFailed,
    onRetryNextPage: artistsState.onRetryNextPage,
  };

  return {
    count: artistsState.artists.length,
    noun: 'artist',
    options: ARTIST_SORT_OPTIONS,
    isLoading: artistsState.isLoading,
    error: artistsState.artists.length === 0 ? artistsState.error : null,
    onRetry: artistsState.refetch,
    content: createElement(ArtistsGrid, {
      artists: artistsState.artists.map(toArtistTile),
      emptyLabel: 'No artists yet',
      refresh,
      onArtistPress: (artistKey) => {
        const artist = findByKey(artistsState.artists, artistKey);
        if (artist !== undefined) onArtistPress(artist);
      },
      paging,
    }),
  };
}
