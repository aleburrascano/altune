import type { DetailHandoffs, Navigator } from '@shared/navigation';
import { trackToDiscoveryResult } from '@shared/catalog';
import type { AlbumGroup, ArtistGroup } from '@features/library/core/library/groups';
import type { DiscoveryResult, PlaylistResponse, TrackResponse } from '@shared/catalog';
import {
  albumToDiscoveryResult,
  artistToDiscoveryResult,
} from '@features/library/core/library/toDiscovery';

function buildNavigation(navigator: Navigator, handoffs: DetailHandoffs) {
  function toDetail(item: DiscoveryResult) {
    return handoffs.href('/library/detail', item);
  }
  return {
    navigateToTrack: (t: TrackResponse) => navigator.push(toDetail(trackToDiscoveryResult(t))),
    navigateToAlbum: (a: AlbumGroup) => navigator.push(toDetail(albumToDiscoveryResult(a))),
    navigateToArtist: (a: ArtistGroup) => navigator.push(toDetail(artistToDiscoveryResult(a))),
    navigateToPlaylist: (p: PlaylistResponse) => navigator.push(`/library/playlist/${p.id}`),
  };
}

export function libraryNavigation(navigator: Navigator, handoffs: DetailHandoffs) {
  return buildNavigation(navigator, handoffs);
}
