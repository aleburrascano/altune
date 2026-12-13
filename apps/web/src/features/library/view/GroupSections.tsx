import { albumLine, artistLine, coversOf, playlistLine } from '@features/library/core/display';
import type { LibrarySort } from '@features/library/core/libraryView';
import {
  albumsOptions,
  artistsOptions,
  loadedItems,
  playlistsOptions,
} from '@features/library/core/queries';
import { albumPath, artistPath, playlistPath } from '@features/library/core/routes';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { LinkCards } from '@features/library/view/LinkCards';
import { PagedBody } from '@features/library/view/PagedBody';
import { strings } from '@generated/strings';
import { useInfiniteQuery } from '@tanstack/react-query';

interface GroupSectionProps {
  q: string;
  sort: LibrarySort;
}

export function AlbumsSection({ q, sort }: GroupSectionProps) {
  const { library } = useLibraryPorts();
  const query = useInfiniteQuery(albumsOptions(library, q, sort));
  const albums = loadedItems(query.data);
  return (
    <PagedBody
      query={query}
      count={albums.length}
      failed={strings.library.albums.failed}
      retryAction="library-browse.albums.retry"
      loadingText={strings.library.albums.loading.status}
      emptyText={q === '' ? strings.library.albums.empty : strings.library.albums.noMatch.empty}
    >
      <LinkCards
        shape="square"
        icon="album"
        items={albums.map((album) => ({
          key: album.key,
          to: albumPath(album),
          title: album.album,
          line: albumLine(album),
          imageUrls: coversOf(album.artworkUrl),
        }))}
      />
    </PagedBody>
  );
}

export function ArtistsSection({ q, sort }: GroupSectionProps) {
  const { library } = useLibraryPorts();
  const query = useInfiniteQuery(artistsOptions(library, q, sort));
  const artists = loadedItems(query.data);
  return (
    <PagedBody
      query={query}
      count={artists.length}
      failed={strings.library.artists.failed}
      retryAction="library-browse.artists.retry"
      loadingText={strings.library.artists.loading.status}
      emptyText={q === '' ? strings.library.artists.empty : strings.library.artists.noMatch.empty}
    >
      <LinkCards
        shape="round"
        icon="artist"
        items={artists.map((artist) => ({
          key: artist.key,
          to: artistPath(artist),
          title: artist.artist,
          line: artistLine(artist),
          imageUrls: coversOf(artist.artworkUrl),
        }))}
      />
    </PagedBody>
  );
}

interface PlaylistsSectionProps {
  sort: 'recent' | 'az';
}

export function PlaylistsSection({ sort }: PlaylistsSectionProps) {
  const { playlists } = useLibraryPorts();
  const query = useInfiniteQuery(playlistsOptions(playlists, sort));
  const items = loadedItems(query.data);
  return (
    <PagedBody
      query={query}
      count={items.length}
      failed={strings.library.playlists.failed}
      retryAction="library-browse.playlists.retry"
      loadingText={strings.library.playlists.loading.status}
      emptyText={strings.library.playlists.empty}
    >
      <LinkCards
        shape="square"
        icon="playlist"
        items={items.map((playlist) => ({
          key: playlist.id,
          to: playlistPath(playlist),
          title: playlist.name,
          line: playlistLine(playlist),
          imageUrls: playlist.artworkUrls,
        }))}
      />
    </PagedBody>
  );
}
