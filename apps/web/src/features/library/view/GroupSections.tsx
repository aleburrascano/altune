import { albumLine, artistLine, coversOf, playlistLine } from '@features/library/core/display';
import type { LibrarySort } from '@features/library/core/libraryView';
import {
  albumsOptions,
  artistsOptions,
  loadedItems,
  playlistsOptions,
} from '@features/library/core/queries';
import { albumPath, artistPath, playlistPath } from '@features/library/core/routes';
import type { AlbumGroup } from '@features/library/core/types';
import { FindMusicLink } from '@features/library/view/FindMusicLink';
import { useLibraryPorts } from '@features/library/view/LibraryProvider';
import { LinkCards } from '@features/library/view/LinkCards';
import { PagedBody } from '@features/library/view/PagedBody';
import { strings } from '@generated/strings';
import { ActionButton } from '@shared/actions';
import { Icon } from '@shared/icons';
import { useInfiniteQuery } from '@tanstack/react-query';

interface GroupSectionProps {
  q: string;
  sort: LibrarySort;
}

function albumCards(albums: readonly AlbumGroup[]) {
  return (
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
  );
}

interface ArtistAlbumsSectionProps {
  artistKey: string;
}

export function ArtistAlbumsSection({ artistKey }: ArtistAlbumsSectionProps) {
  const { library } = useLibraryPorts();
  const query = useInfiniteQuery(albumsOptions(library, '', null, artistKey));
  const albums = loadedItems(query.data);
  if (query.status === 'success' && albums.length === 0) return null;
  return (
    <section aria-label={strings.library.chip.albums.title} className="section">
      <div className="section-head">
        <h2 className="section-title">{strings.library.chip.albums.title}</h2>
      </div>
      <PagedBody
        query={query}
        count={albums.length}
        failed={strings.library.albums.failed}
        retryAction="library-browse.albums.retry"
        loadingText={strings.library.albums.loading.status}
        emptyText={strings.library.albums.none.body}
      >
        {albumCards(albums)}
      </PagedBody>
    </section>
  );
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
      emptyTitle={q === '' ? strings.library.albums.none.title : undefined}
      emptyText={q === '' ? strings.library.albums.none.body : strings.library.albums.noMatch.empty}
      emptyAction={q === '' ? <FindMusicLink /> : undefined}
    >
      {albumCards(albums)}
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
      emptyTitle={q === '' ? strings.library.artists.none.title : undefined}
      emptyText={
        q === '' ? strings.library.artists.none.body : strings.library.artists.noMatch.empty
      }
      emptyAction={q === '' ? <FindMusicLink /> : undefined}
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
  q: string;
  sort: 'recent' | 'az';
  onNew: () => void;
}

export function PlaylistsSection({ q, sort, onNew }: PlaylistsSectionProps) {
  const { playlists } = useLibraryPorts();
  const query = useInfiniteQuery(playlistsOptions(playlists, q, sort));
  const items = loadedItems(query.data);
  return (
    <PagedBody
      query={query}
      count={items.length}
      failed={strings.library.playlists.failed}
      retryAction="library-browse.playlists.retry"
      loadingText={strings.library.playlists.loading.status}
      emptyTitle={q === '' ? strings.library.playlists.none.title : undefined}
      emptyText={
        q === '' ? strings.library.playlists.none.body : strings.library.playlists.noMatch.empty
      }
      emptyAction={
        q === '' ? (
          <ActionButton action="playlists.new.open" className="btn" onAct={onNew}>
            <Icon name="add" size={18} />
            {strings.library.playlist.new.action}
          </ActionButton>
        ) : undefined
      }
    >
      <p className="muted num" aria-live="polite">
        {strings.library.playlists.count({ count: query.data?.pages[0]?.total ?? 0 })}
      </p>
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
