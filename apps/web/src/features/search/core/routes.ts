import type { Hit, HitKind, HitSource } from '@features/search/core/hit';

export const SEARCH_PATH = '/search';

export const SEARCH_ROUTE_PATTERNS = {
  track: '/track/:provider/:externalId',
  album: '/album/:provider/:externalId',
  artist: '/artist/:provider/:externalId',
  artistUnreleased: '/artist/:provider/:externalId/unreleased',
} as const;

export const QUERY_PARAM = 'q';

const FEATURING_PATH = '/library/featuring';

export function featuringPath(name: string): string {
  return `${FEATURING_PATH}?${new URLSearchParams({ name }).toString()}`;
}

export type DetailKind = 'track' | 'album' | 'artist';

function detailKindOf(kind: HitKind): DetailKind | null {
  return kind === 'other' ? null : kind;
}

export function searchPath(query: string): string {
  const text = new URLSearchParams({ [QUERY_PARAM]: query }).toString();
  return query === '' ? SEARCH_PATH : `${SEARCH_PATH}?${text}`;
}

function sourceOf(hit: Hit): HitSource | null {
  return hit.sources.find((source) => source.externalId !== '') ?? null;
}

function recoveryQuery(hit: Hit): string {
  return hit.subtitle === null ? hit.title : `${hit.title} ${hit.subtitle}`;
}

export const SEARCH_ID_PARAM = 'sid';

export function detailPath(hit: Hit, searchId: string | null = null): string | null {
  const kind = detailKindOf(hit.kind);
  const source = sourceOf(hit);
  if (kind === null || source === null) return null;
  const params = new URLSearchParams({ [QUERY_PARAM]: recoveryQuery(hit) });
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
