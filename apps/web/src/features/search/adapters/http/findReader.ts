import {
  hitKindOf,
  parseLinks,
  parseOwned,
  parseSource,
} from '@features/search/adapters/http/readers';
import type { Hit, HitKind } from '@features/search/core/hit';
import { NO_DETAILS } from '@features/search/core/hit';
import type { HitSection, SearchPage } from '@features/search/core/resultPage';
import {
  fieldsOf,
  flagOf,
  listOf,
  listOrNone,
  numberOrNull,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

function parseArtist(value: unknown, at: string): string {
  return textOf(value, at);
}

export function parseFoundItem(value: unknown, at: string): Hit {
  const fields = fieldsOf(value, at);
  const artists = listOrNone(fields.artists, `${at}.artists`, parseArtist);
  const sources = listOrNone(fields.sources, `${at}.sources`, parseSource);
  const owned = parseOwned(fields.owned, `${at}.owned`);
  return {
    kind: hitKindOf(fields.kind),
    title: textOf(fields.title, `${at}.title`),
    subtitle: artists.length === 0 ? null : artists.join(', '),
    imageUrl: webUrlOrNull(textOrNull(fields.image_url, `${at}.image_url`)),
    identityKey: textOf(fields.identity_key, `${at}.identity_key`),
    favoriteKey: textOf(fields.favorite_key, `${at}.favorite_key`),
    sources,
    year: numberOrNull(fields.year, `${at}.year`),
    durationSeconds: numberOrNull(fields.duration_seconds, `${at}.duration_seconds`),
    explicit: flagOf(fields.explicit, `${at}.explicit`),
    album: textOrNull(fields.album, `${at}.album`),
    isrc: null,
    genre: null,
    mbid: null,
    trackNumber: null,
    previewUrl: null,
    featuredArtists: [],
    links: parseLinks(fields.sources, `${at}.sources`),
    details: NO_DETAILS,
    hasLyrics: false,
    inLibrary: owned !== null,
    collapsedArtists: 0,
    trackCount: null,
    recordType: 'unknown',
    ownedTrackId: owned?.trackId ?? null,
    ownedStatus: owned?.status ?? null,
    ownedCount: null,
    resultSignature: null,
    confidence: null,
  };
}

function parseFoundSection(value: unknown, at: string): HitSection {
  const fields = fieldsOf(value, at);
  return {
    kind: hitKindOf(fields.kind),
    hasMore: flagOf(fields.has_more, `${at}.has_more`),
    items: listOrNone(fields.items, `${at}.items`, parseFoundItem),
  };
}

function wantedIn(kinds: readonly HitKind[], kind: HitKind): boolean {
  return kinds.length === 0 || kinds.includes(kind);
}

export function parseFoundPage(value: unknown, kinds: readonly HitKind[]): SearchPage {
  const at = 'search';
  const fields = fieldsOf(value, at);
  const query = textOf(fields.query, `${at}.query`);
  const top =
    fields.top_result === undefined || fields.top_result === null
      ? null
      : parseFoundItem(fields.top_result, `${at}.top_result`);
  const topResult = top !== null && wantedIn(kinds, top.kind) ? top : null;
  const sections = listOf(fields.sections, `${at}.sections`, parseFoundSection).filter((section) =>
    wantedIn(kinds, section.kind),
  );
  const found = sections.flatMap((section) => section.items);
  const results = topResult === null ? found : [topResult, ...found];
  return {
    query,
    related: [],
    providers: [],
    offset: 0,
    hasMore: false,
    total: results.length,
    partial: false,
    searchId: textOf(fields.search_id, `${at}.search_id`),
    correctedQuery: null,
    originalQuery: null,
    topResult,
    sections,
    results,
  };
}
