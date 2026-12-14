import type {
  ContentFailure,
  FavoriteEntry,
  FavoriteKind,
  FavoriteList,
  FeaturedArtist,
  FeaturedRole,
  HistoryEntry,
  Hit,
  HitDetails,
  HitKind,
  HitList,
  HitSection,
  HitSource,
  OwnedStatus,
  ProviderOutcome,
  ProviderStatus,
  RecordType,
  RelatedGroup,
  RelationshipKind,
  SearchPage,
  SearchProviderOutcome,
  SourceLink,
  Suggestion,
  SuggestionKind,
} from '@features/search/core/hit';
import type { Fields } from '@shared/apiClient';
import {
  fieldsOf,
  flagOf,
  flagOrNull,
  listOf,
  listOrNone,
  numberOf,
  numberOrNull,
  oneOf,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

const HIT_KINDS: readonly HitKind[] = ['track', 'album', 'artist', 'playlist', 'other'];
const OWNED_STATUSES: readonly OwnedStatus[] = ['pending', 'ready', 'failed', 'unknown'];
const RECORD_TYPES: readonly RecordType[] = ['album', 'single', 'ep', 'compilation', 'unknown'];
const SUGGESTION_KINDS: readonly SuggestionKind[] = ['artist', 'track', 'album', 'query', 'other'];
const NO_FIELDS: Fields = Object.freeze({});

function hitKindOf(value: unknown): HitKind {
  return oneOf(value, HIT_KINDS, 'other');
}

function parseSource(value: unknown, at: string): HitSource {
  const fields = fieldsOf(value, at);
  return {
    provider: textOf(fields.provider, `${at}.provider`),
    externalId: textOf(fields.external_id, `${at}.external_id`),
  };
}

const FEATURED_ROLES: readonly FeaturedRole[] = ['featured', 'unknown'];
const PROVIDER_STATUSES: readonly ProviderStatus[] = [
  'ok',
  'timeout',
  'error',
  'rate_limited',
  'circuit_open',
  'pending',
  'unknown',
];
const RELATIONSHIPS: readonly RelationshipKind[] = [
  'library_matches',
  'album_tracks',
  'artist_albums',
  'other',
];

export function parseFeaturedArtist(value: unknown, at: string): FeaturedArtist {
  const fields = fieldsOf(value, at);
  return {
    name: textOf(fields.name, `${at}.name`),
    role: oneOf(fields.role, FEATURED_ROLES, 'unknown'),
  };
}

const UNKNOWN_PROVIDER = 'unknown';

function parseLink(value: unknown, at: string): SourceLink | null {
  const fields = fieldsOf(value, at);
  const url = webUrlOrNull(textOrNull(fields.url, `${at}.url`));
  const provider = textOf(fields.provider, `${at}.provider`);
  return url === null || provider === UNKNOWN_PROVIDER ? null : { provider, url };
}

export function parseLinks(value: unknown, at: string): readonly SourceLink[] {
  return listOrNone(value, at, parseLink).filter((link) => link !== null);
}

function parseDetails(extras: Fields, at: string): HitDetails {
  return {
    disambiguation: textOrNull(extras.disambiguation, `${at}.disambiguation`),
    composer: textOrNull(extras.composer, `${at}.composer`),
    copyright: textOrNull(extras.copyright, `${at}.copyright`),
    discNumber: numberOrNull(extras.disc_number, `${at}.disc_number`),
    recordLabel: textOrNull(extras.record_label, `${at}.record_label`),
    releaseDate: textOrNull(extras.release_date, `${at}.release_date`),
    secondaryTypes: textOrNull(extras.secondary_types, `${at}.secondary_types`),
    tags: textOrNull(extras.mb_tags, `${at}.mb_tags`),
    area: textOrNull(extras.area, `${at}.area`),
    artistType: textOrNull(extras.artist_type, `${at}.artist_type`),
    bio: textOrNull(extras.bio, `${at}.bio`),
    fanCount: numberOrNull(extras.nb_fan, `${at}.nb_fan`),
  };
}

export function ownedStatusOf(extras: Fields, at: string): OwnedStatus | null {
  if (textOrNull(extras.owned_track_id, `${at}.owned_track_id`) === null) return null;
  return oneOf(extras.owned_acquisition_status, OWNED_STATUSES, 'unknown');
}

export function optionalFields(value: unknown, at: string): Fields {
  return value === undefined || value === null ? NO_FIELDS : fieldsOf(value, at);
}

function parseHit(value: unknown, at: string): Hit {
  const fields = fieldsOf(value, at);
  const extras = optionalFields(fields.extras, `${at}.extras`);
  const extraAt = `${at}.extras`;
  return {
    kind: hitKindOf(fields.kind),
    title: textOf(fields.title, `${at}.title`),
    subtitle: textOrNull(fields.subtitle, `${at}.subtitle`),
    imageUrl: webUrlOrNull(textOrNull(fields.image_url, `${at}.image_url`)),
    identityKey: textOrNull(fields.identity_key, `${at}.identity_key`),
    favoriteKey: textOrNull(fields.favorite_key, `${at}.favorite_key`) ?? '',
    sources: listOrNone(fields.sources, `${at}.sources`, parseSource),
    year: numberOrNull(extras.year, `${extraAt}.year`),
    durationSeconds: numberOrNull(extras.duration, `${extraAt}.duration`),
    explicit: flagOrNull(extras.explicit, `${extraAt}.explicit`),
    album: textOrNull(extras.album, `${extraAt}.album`),
    isrc: textOrNull(extras.isrc, `${extraAt}.isrc`),
    genre: textOrNull(extras.genre, `${extraAt}.genre`),
    mbid: textOrNull(extras.mbid, `${extraAt}.mbid`),
    trackNumber: numberOrNull(extras.track_number, `${extraAt}.track_number`),
    previewUrl: webUrlOrNull(textOrNull(extras.preview_url, `${extraAt}.preview_url`)),
    featuredArtists: listOrNone(
      extras.featured_artists,
      `${extraAt}.featured_artists`,
      parseFeaturedArtist,
    ),
    links: parseLinks(fields.sources, `${at}.sources`),
    details: parseDetails(extras, extraAt),
    hasLyrics: flagOrNull(extras.has_lyrics, `${extraAt}.has_lyrics`) ?? false,
    inLibrary: extras.source === 'library',
    collapsedArtists: listOrNone(
      extras.collapsed_artists,
      `${extraAt}.collapsed_artists`,
      (value, collapsedAt) => fieldsOf(value, collapsedAt),
    ).length,
    trackCount: numberOrNull(extras.track_count, `${extraAt}.track_count`),
    recordType: oneOf(extras.record_type, RECORD_TYPES, 'unknown'),
    ownedTrackId: textOrNull(extras.owned_track_id, `${extraAt}.owned_track_id`),
    ownedStatus: ownedStatusOf(extras, extraAt),
    ownedCount: numberOrNull(extras.owned_count, `${extraAt}.owned_count`),
    resultSignature: textOrNull(fields.result_signature, `${at}.result_signature`),
    confidence: textOrNull(fields.confidence, `${at}.confidence`),
  };
}

function parseSection(value: unknown, at: string): HitSection {
  const fields = fieldsOf(value, at);
  return {
    kind: hitKindOf(fields.kind),
    hasMore: flagOf(fields.has_more, `${at}.has_more`),
    items: listOrNone(fields.items, `${at}.items`, parseHit),
  };
}

function parseTopResult(value: unknown, at: string): Hit | null {
  return value === undefined || value === null ? null : parseHit(value, at);
}

function parseProviderOutcome(value: unknown, at: string): SearchProviderOutcome {
  const fields = fieldsOf(value, at);
  return {
    provider: textOf(fields.provider, `${at}.provider`),
    status: oneOf(fields.status, PROVIDER_STATUSES, 'unknown'),
  };
}

function parseRelatedGroup(value: unknown, at: string): RelatedGroup {
  const fields = fieldsOf(value, at);
  return {
    relationship: oneOf(fields.relationship, RELATIONSHIPS, 'other'),
    relatedTo: textOf(fields.related_to, `${at}.related_to`),
    items: listOrNone(fields.items, `${at}.items`, parseHit),
  };
}

export function parseSearchPage(value: unknown): SearchPage {
  const at = 'search';
  const fields = fieldsOf(value, at);
  const results = listOrNone(fields.results, `${at}.results`, parseHit);
  return {
    related: listOrNone(fields.related, `${at}.related`, parseRelatedGroup),
    providers: listOrNone(fields.providers, `${at}.providers`, parseProviderOutcome),
    query: textOf(fields.query, `${at}.query`),
    offset: numberOrNull(fields.offset, `${at}.offset`) ?? 0,
    hasMore: flagOrNull(fields.has_more, `${at}.has_more`) ?? false,
    total: numberOrNull(fields.total, `${at}.total`) ?? results.length,
    partial: flagOrNull(fields.partial, `${at}.partial`) ?? false,
    searchId: textOrNull(fields.search_id, `${at}.search_id`),
    correctedQuery: textOrNull(fields.corrected_query, `${at}.corrected_query`),
    originalQuery: textOrNull(fields.original_query, `${at}.original_query`),
    topResult: parseTopResult(fields.top_result, `${at}.top_result`),
    sections: listOrNone(fields.sections, `${at}.sections`, parseSection),
    results,
  };
}

function parseSuggestion(value: unknown, at: string): Suggestion {
  const fields = fieldsOf(value, at);
  return {
    text: textOf(fields.text, `${at}.text`),
    kind: oneOf(fields.kind, SUGGESTION_KINDS, 'other'),
  };
}

export function parseSuggestions(value: unknown): readonly Suggestion[] {
  const fields = fieldsOf(value, 'suggest');
  return listOrNone(fields.suggestions, 'suggest.suggestions', parseSuggestion);
}

function parseHistoryEntry(value: unknown, at: string): HistoryEntry {
  const fields = fieldsOf(value, at);
  return {
    query: textOf(fields.query, `${at}.query`),
    executedAt: textOf(fields.executed_at, `${at}.executed_at`),
  };
}

export function parseHistory(value: unknown): readonly HistoryEntry[] {
  const fields = fieldsOf(value, 'history');
  return listOrNone(fields.items, 'history.items', parseHistoryEntry);
}

const FAVORITE_KINDS: readonly FavoriteKind[] = ['track', 'album', 'artist', 'playlist', 'other'];

function favoriteSourceOf(fields: Fields, at: string): HitSource | null {
  const provider = textOrNull(fields.provider, `${at}.provider`);
  const externalId = textOrNull(fields.external_id, `${at}.external_id`);
  if (provider === null || provider === UNKNOWN_PROVIDER) return null;
  return externalId === null || externalId === '' ? null : { provider, externalId };
}

function parseFavorite(value: unknown, at: string): FavoriteEntry {
  const fields = fieldsOf(value, at);
  return {
    key: textOf(fields.key, `${at}.key`),
    kind: oneOf(fields.kind, FAVORITE_KINDS, 'other'),
    title: textOf(fields.title, `${at}.title`),
    subtitle: textOrNull(fields.subtitle, `${at}.subtitle`),
    imageUrl: webUrlOrNull(textOrNull(fields.image_url, `${at}.image_url`)),
    source: favoriteSourceOf(fields, at),
  };
}

export function parseFavorites(value: unknown): FavoriteList {
  const fields = fieldsOf(value, 'favorites');
  const items = listOf(fields.items, 'favorites.items', parseFavorite).filter(
    (entry) => entry.key !== '',
  );
  return { items, total: numberOf(fields.total, 'favorites.total') };
}

function outcomeOf(status: unknown): ProviderOutcome {
  if (status === 'ok') return 'ok';
  return status === 'pending' ? 'pending' : 'failed';
}

const FAILURE_NAMES: Readonly<Record<string, ContentFailure>> = {
  content_unserved: 'unserved',
  provider_timeout: 'timeout',
  provider_rate_limited: 'rate_limited',
  provider_circuit_open: 'circuit_open',
  provider_error: 'error',
};

function failureOf(value: unknown, at: string): ContentFailure | null {
  const code = textOrNull(value, at);
  if (code === null || code === '') return null;
  return FAILURE_NAMES[code.slice(code.lastIndexOf('.') + 1)] ?? 'unknown';
}

export function parseHitList(value: unknown, at: string): HitList {
  const fields = fieldsOf(value, at);
  const provider = textOrNull(fields.provider_name, `${at}.provider_name`);
  return {
    items: listOrNone(fields.items, `${at}.items`, parseHit),
    outcome: outcomeOf(fields.status),
    failure: failureOf(fields.code, `${at}.code`),
    partial: flagOrNull(fields.partial, `${at}.partial`) ?? false,
    provider: provider === UNKNOWN_PROVIDER ? null : provider,
  };
}
