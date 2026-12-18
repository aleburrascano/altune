import type { FavoriteKind } from '@features/search/core/favorites';
import type { Hit, HitSource } from '@features/search/core/hit';
import { UNKNOWN_PROVIDER } from '@features/search/core/providers';
import { SEARCH_QUERY_PARAM } from '@shared/routes';

export const SEARCH_ROUTE_PATTERNS = {
  track: '/track/:provider/:externalId',
  album: '/album/:provider/:externalId',
  artist: '/artist/:provider/:externalId',
  artistUnreleased: '/artist/:provider/:externalId/unreleased',
} as const;

export const QUERY_PARAM = SEARCH_QUERY_PARAM;

export const FAVORITES_PATH = '/favorites';

const FEATURING_PATH = '/library/featuring';

export function featuringPath(name: string): string {
  return `${FEATURING_PATH}?${new URLSearchParams({ name }).toString()}`;
}

export type DetailKind = 'track' | 'album' | 'artist';

function detailKindOf(kind: FavoriteKind): DetailKind | null {
  return kind === 'track' || kind === 'album' || kind === 'artist' ? kind : null;
}

export function sourceOf(hit: Hit): HitSource | null {
  return (
    hit.sources.find(
      (source) => source.externalId !== '' && source.provider !== UNKNOWN_PROVIDER,
    ) ?? null
  );
}

interface Titled {
  readonly title: string;
  readonly subtitle: string | null;
}

export function recoveryQuery(target: Titled): string {
  return target.subtitle === null ? target.title : `${target.title} ${target.subtitle}`;
}

export const SEARCH_ID_PARAM = 'sid';

interface DetailTarget {
  readonly kind: FavoriteKind;
  readonly title: string;
  readonly subtitle: string | null;
  readonly source: HitSource | null;
}

export function detailPath(hit: Hit, searchId: string | null = null): string | null {
  return detailPathOf({ ...hit, source: sourceOf(hit) }, searchId);
}

export function detailPathOf(target: DetailTarget, searchId: string | null = null): string | null {
  const kind = detailKindOf(target.kind);
  const source = target.source;
  if (kind === null || source === null) return null;
  const params = new URLSearchParams({ [QUERY_PARAM]: recoveryQuery(target) });
  if (searchId !== null && searchId !== '') params.set(SEARCH_ID_PARAM, searchId);
  const query = params.toString();
  const provider = encodeURIComponent(source.provider);
  return `/${kind}/${provider}/${encodeURIComponent(source.externalId)}?${query}`;
}

export function artistUnreleasedPath(artistDetailPath: string): string {
  const at = artistDetailPath.indexOf('?');
  return at < 0
    ? `${artistDetailPath}/unreleased`
    : `${artistDetailPath.slice(0, at)}/unreleased${artistDetailPath.slice(at)}`;
}

export function sameSource(hit: Hit, wanted: HitSource): boolean {
  return hit.sources.some(
    (source) => source.provider === wanted.provider && source.externalId === wanted.externalId,
  );
}
