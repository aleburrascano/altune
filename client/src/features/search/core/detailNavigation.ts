import type { DiscoveryResult, FeaturedArtist } from '@shared/catalog';
import type { DetailHandoffs, Href, Navigator, TabRoot } from '@shared/navigation';
import type { UnreleasedWhere } from '@features/search/core/unreleasedView';

export type DetailRoute = `/${TabRoot}/detail`;
type FeaturingRoute = `/${TabRoot}/featuring`;
type UnreleasedRoute = `/${TabRoot}/unreleased`;

export function detailRouteFor(tabRoot: TabRoot): DetailRoute {
  return `/${tabRoot}/detail`;
}

function featuringRouteFor(detailRoute: DetailRoute): FeaturingRoute {
  return detailRoute === '/library/detail' ? '/library/featuring' : '/discover/featuring';
}

export function openDetail(
  navigator: Navigator,
  handoffs: DetailHandoffs,
  detailRoute: DetailRoute,
  picked: DiscoveryResult,
): void {
  navigator.push(handoffs.href(detailRoute, picked));
}

export function featuringHref(detailRoute: DetailRoute, artist: FeaturedArtist): Href {
  return {
    pathname: featuringRouteFor(detailRoute),
    params: {
      name: artist.name,
      ...(artist.mbid !== null && artist.mbid !== '' && { mbid: artist.mbid }),
      ...(artist.deezer_id != null && { deezer_id: String(artist.deezer_id) }),
    },
  };
}

function unreleasedRouteFor(detailRoute: DetailRoute): UnreleasedRoute {
  return detailRoute === '/library/detail' ? '/library/unreleased' : '/discover/unreleased';
}

export function unreleasedHref(
  handoffs: DetailHandoffs,
  detailRoute: DetailRoute,
  artist: DiscoveryResult,
  where: UnreleasedWhere,
): Href {
  const { pathname, params } = handoffs.href(unreleasedRouteFor(detailRoute), artist);
  return { pathname, params: { ...params, where } };
}
