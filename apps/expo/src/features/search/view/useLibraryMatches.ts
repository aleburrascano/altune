import { useQuery } from '@tanstack/react-query';

import type { TrackResponse, DiscoveryResult } from '@shared/catalog';
import { libraryKeys, STALE } from '@shared/query';
import type { Present, WireQuery } from '@shared/wire';
import type { LibraryAlbum } from '@features/search/core/content';
import type { DetailPort } from '@features/search/ports/detailPorts';
import { useDetailPort } from '@features/search/view/detail/Provider';
import { DETAIL_LIST_CAP } from '@features/search/core/contentStatus';

const LOOKUP_LIMIT = 200;
const LOOKUP_MAX_PAGES = 5;

interface Lookup {
  items: readonly TrackResponse[];
  complete: boolean;
}
export type LibraryMatches = readonly TrackResponse[] & { complete?: boolean };

type TrackQuery = WireQuery<'/v1/tracks', 'get'>;
type AlbumKeyFilter = Present<Pick<TrackQuery, 'album_key'>, 'album_key'>;
type ArtistKeyFilter = Present<Pick<TrackQuery, 'artist_key'>, 'artist_key'>;
type TrackKeyFilter = AlbumKeyFilter | ArtistKeyFilter;

function cacheKeyOf(filter: TrackKeyFilter | null): string {
  if (filter === null) return '';
  return 'album_key' in filter
    ? `album_key:${filter.album_key}`
    : `artist_key:${filter.artist_key}`;
}

async function fetchLookup(
  port: DetailPort,
  filter: TrackKeyFilter,
  signal?: AbortSignal,
): Promise<Lookup> {
  const items: TrackResponse[] = [];
  for (let page = 0; page < LOOKUP_MAX_PAGES; page++) {
    const res = await port.getTracks(
      { limit: LOOKUP_LIMIT, offset: items.length, ...filter },
      signal,
    );
    items.push(...res.items);
    if (!res.has_more || res.items.length === 0) return { items, complete: true };
  }
  return { items, complete: false };
}

function useLibraryLookup(filter: TrackKeyFilter | null): LibraryMatches {
  const port = useDetailPort();
  const { data: lookup, isError } = useQuery({
    queryKey: libraryKeys.lookup(cacheKeyOf(filter)),
    queryFn: ({ signal }) => (filter === null ? emptyLookup() : fetchLookup(port, filter, signal)),
    enabled: filter !== null,
    staleTime: STALE.minute,
  });
  const { items, complete } = lookup ?? { items: [], complete: !isError };
  return Object.assign([...items], { complete });
}

function emptyLookup(): Promise<Lookup> {
  return Promise.resolve({ items: [], complete: true });
}

function keyOrNull(entity: DiscoveryResult): string | null {
  const key = entity.identity_key;
  return key === undefined || key === '' ? null : key;
}

export function useLibraryTracksForAlbum(album: DiscoveryResult): LibraryMatches {
  const key = keyOrNull(album);
  return useLibraryLookup(key === null ? null : { album_key: key });
}

export function useLibraryTracksForArtist(artist: DiscoveryResult): LibraryMatches {
  const key = keyOrNull(artist);
  return useLibraryLookup(key === null ? null : { artist_key: key });
}

function albumExtrasFor(group: LibraryAlbum) {
  return {
    track_count: group.track_count,
    ...(group.year != null && { year: group.year }),
  };
}

function albumIdentity(group: LibraryAlbum) {
  return {
    title: group.album,
    subtitle: group.artist,
    identity_key: group.identity_key,
    image_url: group.artwork_url,
  };
}

function albumFromLibraryGroup(group: LibraryAlbum): DiscoveryResult {
  return {
    kind: 'album',
    ...albumIdentity(group),
    confidence: 'high',
    sources: [],
    extras: albumExtrasFor(group),
  };
}

export function useLibraryAlbumsForArtist(
  artist: DiscoveryResult,
  enabled: boolean,
): DiscoveryResult[] {
  const port = useDetailPort();
  const artistKey = keyOrNull(artist);
  const { data: response } = useQuery({
    queryKey: libraryKeys.albums(`artist_key:${artistKey ?? ''}`, 'recent', DETAIL_LIST_CAP),
    queryFn: ({ signal }) =>
      port.getLibraryAlbums(
        { artist_key: artistKey ?? '', sort: 'recent', limit: DETAIL_LIST_CAP },
        signal,
      ),
    enabled: enabled && artistKey !== null,
    staleTime: STALE.minute,
  });
  if (!response) return [];
  return response.items.map(albumFromLibraryGroup);
}
