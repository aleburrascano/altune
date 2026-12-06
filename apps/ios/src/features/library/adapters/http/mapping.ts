import type { WireComponents } from '@shared/apiClient';

import type {
  AlbumGroup,
  AlbumsPage,
  ArtistGroup,
  ArtistsPage,
} from '@features/library/core/libraryGroups';

type Schemas = WireComponents['schemas'];
type WireAlbumGroup = Schemas['AlbumGroupDTO'];
type WireArtistGroup = Schemas['ArtistGroupDTO'];
type WireAlbumsPage = Schemas['ListAlbumsResponse'];
type WireArtistsPage = Schemas['ListArtistsResponse'];

function toAlbumGroup(wire: WireAlbumGroup): AlbumGroup {
  return {
    key: wire.key,
    identity_key: wire.identity_key,
    album: wire.album,
    artist: wire.artist,
    artwork_url: wire.artwork_url,
    year: wire.year,
    track_count: wire.track_count,
    most_recent_added_at: wire.most_recent_added_at,
  };
}

function toArtistGroup(wire: WireArtistGroup): ArtistGroup {
  return {
    key: wire.key,
    identity_key: wire.identity_key,
    artist: wire.artist,
    artwork_url: wire.artwork_url,
    track_count: wire.track_count,
    most_recent_added_at: wire.most_recent_added_at,
  };
}

export function toAlbumsPage(wire: WireAlbumsPage): AlbumsPage {
  return { items: wire.items.map(toAlbumGroup), total: wire.total };
}

export function toArtistsPage(wire: WireArtistsPage): ArtistsPage {
  return { items: wire.items.map(toArtistGroup), total: wire.total };
}
