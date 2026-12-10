import {
  fieldsOf,
  flagOf,
  flagOrNull,
  listOf,
  listOrNone,
  numberOrNull,
  oneOf,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import type { Fields } from '@shared/apiClient';
import type {
  FavoriteEntry,
  HistoryEntry,
  Hit,
  HitKind,
  HitList,
  HitSection,
  HitSource,
  OwnedStatus,
  ProviderOutcome,
  SearchPage,
  SearchProviderOutcome,
  Suggestion,
  SuggestionKind,
} from '@features/search/core/hit';
import { webUrlOrNull } from '@shared/ui';

const HIT_KINDS: readonly HitKind[] = ['track', 'album', 'artist', 'other'];
const OWNED_STATUSES: readonly OwnedStatus[] = ['pending', 'ready', 'failed', 'unknown'];
const SUGGESTION_KINDS: readonly SuggestionKind[] = ['artist', 'track', 'album', 'query', 'other'];
const NO_FIELDS: Fields = Object.freeze({});

function hitKindOf(value: unknown): HitKind {
  return oneOf(value, HIT_KINDS, 'other');
}

function parseSource(value: unknown, at: string): HitSource {
  const fields = fieldsOf(value, at);
  return {
    provider: textOf(fields['provider'], `${at}.provider`),
    externalId: textOf(fields['external_id'], `${at}.external_id`),
  };
}

function parseFeaturedName(value: unknown, at: string): string {
  return textOf(fieldsOf(value, at)['name'], `${at}.name`);
}

export function ownedStatusOf(extras: Fields, at: string): OwnedStatus | null {
  if (textOrNull(extras['owned_track_id'], `${at}.owned_track_id`) === null) return null;
  return oneOf(extras['owned_acquisition_status'], OWNED_STATUSES, 'unknown');
}

export function optionalFields(value: unknown, at: string): Fields {
  return value === undefined || value === null ? NO_FIELDS : fieldsOf(value, at);
}

function parseHit(value: unknown, at: string): Hit {
  const fields = fieldsOf(value, at);
  const extras = optionalFields(fields['extras'], `${at}.extras`);
  const extraAt = `${at}.extras`;
  return {
    kind: hitKindOf(fields['kind']),
    title: textOf(fields['title'], `${at}.title`),
    subtitle: textOrNull(fields['subtitle'], `${at}.subtitle`),
    imageUrl: webUrlOrNull(textOrNull(fields['image_url'], `${at}.image_url`)),
    identityKey: textOrNull(fields['identity_key'], `${at}.identity_key`),
    favoriteKey: textOrNull(fields['favorite_key'], `${at}.favorite_key`) ?? '',
    sources: listOrNone(fields['sources'], `${at}.sources`, parseSource),
    year: numberOrNull(extras['year'], `${extraAt}.year`),
    durationSeconds: numberOrNull(extras['duration'], `${extraAt}.duration`),
    explicit: flagOrNull(extras['explicit'], `${extraAt}.explicit`),
    album: textOrNull(extras['album'], `${extraAt}.album`),
    isrc: textOrNull(extras['isrc'], `${extraAt}.isrc`),
    genre: textOrNull(extras['genre'], `${extraAt}.genre`),
    mbid: textOrNull(extras['mbid'], `${extraAt}.mbid`),
    trackNumber: numberOrNull(extras['track_number'], `${extraAt}.track_number`),
    previewUrl: webUrlOrNull(textOrNull(extras['preview_url'], `${extraAt}.preview_url`)),
    featuredArtists: listOrNone(
      extras['featured_artists'],
      `${extraAt}.featured_artists`,
      parseFeaturedName,
    ),
    trackCount: numberOrNull(extras['track_count'], `${extraAt}.track_count`),
    ownedTrackId: textOrNull(extras['owned_track_id'], `${extraAt}.owned_track_id`),
    ownedStatus: ownedStatusOf(extras, extraAt),
    ownedCount: numberOrNull(extras['owned_count'], `${extraAt}.owned_count`),
    resultSignature: textOrNull(fields['result_signature'], `${at}.result_signature`),
    confidence: textOrNull(fields['confidence'], `${at}.confidence`),
  };
}

function parseSection(value: unknown, at: string): HitSection {
  const fields = fieldsOf(value, at);
  return {
    kind: hitKindOf(fields['kind']),
    hasMore: flagOf(fields['has_more'], `${at}.has_more`),
    items: listOrNone(fields['items'], `${at}.items`, parseHit),
  };
}

function parseTopResult(value: unknown, at: string): Hit | null {
  return value === undefined || value === null ? null : parseHit(value, at);
}

function parseProviderOutcome(value: unknown, at: string): SearchProviderOutcome {
  const fields = fieldsOf(value, at);
  return {
    provider: textOf(fields['provider'], `${at}.provider`),
    status: textOf(fields['status'], `${at}.status`),
  };
}

export function parseSearchPage(value: unknown): SearchPage {
  const at = 'search';
  const fields = fieldsOf(value, at);
  const results = listOrNone(fields['results'], `${at}.results`, parseHit);
  return {
    providers: listOrNone(fields['providers'], `${at}.providers`, parseProviderOutcome),
    query: textOf(fields['query'], `${at}.query`),
    offset: numberOrNull(fields['offset'], `${at}.offset`) ?? 0,
    hasMore: flagOrNull(fields['has_more'], `${at}.has_more`) ?? false,
    total: numberOrNull(fields['total'], `${at}.total`) ?? results.length,
    partial: flagOrNull(fields['partial'], `${at}.partial`) ?? false,
    searchId: textOrNull(fields['search_id'], `${at}.search_id`),
    correctedQuery: textOrNull(fields['corrected_query'], `${at}.corrected_query`),
    originalQuery: textOrNull(fields['original_query'], `${at}.original_query`),
    topResult: parseTopResult(fields['top_result'], `${at}.top_result`),
    sections: listOrNone(fields['sections'], `${at}.sections`, parseSection),
    results,
  };
}

function parseSuggestion(value: unknown, at: string): Suggestion {
  const fields = fieldsOf(value, at);
  return {
    text: textOf(fields['text'], `${at}.text`),
    kind: oneOf(fields['kind'], SUGGESTION_KINDS, 'other'),
  };
}

export function parseSuggestions(value: unknown): readonly Suggestion[] {
  const fields = fieldsOf(value, 'suggest');
  return listOrNone(fields['suggestions'], 'suggest.suggestions', parseSuggestion);
}

function parseHistoryEntry(value: unknown, at: string): HistoryEntry {
  const fields = fieldsOf(value, at);
  return {
    query: textOf(fields['query'], `${at}.query`),
    executedAt: textOf(fields['executed_at'], `${at}.executed_at`),
  };
}

export function parseHistory(value: unknown): readonly HistoryEntry[] {
  const fields = fieldsOf(value, 'history');
  return listOrNone(fields['items'], 'history.items', parseHistoryEntry);
}

function parseFavorite(value: unknown, at: string): FavoriteEntry {
  const fields = fieldsOf(value, at);
  return {
    key: textOf(fields['key'], `${at}.key`),
    kind: hitKindOf(fields['kind']),
    title: textOf(fields['title'], `${at}.title`),
    subtitle: textOrNull(fields['subtitle'], `${at}.subtitle`),
    imageUrl: webUrlOrNull(textOrNull(fields['image_url'], `${at}.image_url`)),
  };
}

export function parseFavorites(value: unknown): readonly FavoriteEntry[] {
  const fields = fieldsOf(value, 'favorites');
  return listOf(fields['items'], 'favorites.items', parseFavorite).filter(
    (entry) => entry.key !== '',
  );
}

function outcomeOf(status: unknown): ProviderOutcome {
  if (status === 'ok') return 'ok';
  return status === 'pending' ? 'pending' : 'failed';
}

export function parseHitList(value: unknown, at: string): HitList {
  const fields = fieldsOf(value, at);
  return {
    items: listOrNone(fields['items'], `${at}.items`, parseHit),
    outcome: outcomeOf(fields['status']),
  };
}
