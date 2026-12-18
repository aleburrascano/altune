import { hitKindOf } from '@features/search/adapters/http/readers';
import { parseHit } from '@features/search/adapters/http/resultReader';
import { searchUnreleased } from '@features/search/adapters/http/unreleasedHttp';
import type { Hit } from '@features/search/core/hit';
import type {
  HitSection,
  ProviderStatus,
  RelatedGroup,
  RelationshipKind,
  SearchPage,
  SearchProviderOutcome,
} from '@features/search/core/resultPage';
import type { HistoryEntry, Suggestion, SuggestionKind } from '@features/search/core/searchQuery';
import type { SearchPort } from '@features/search/ports/searchPorts';
import type { components } from '@generated/wire.generated';
import type { ApiClient } from '@shared/apiClient';
import {
  fieldsOf,
  flagOf,
  listOf,
  listOrNone,
  numberOf,
  oneOf,
  route,
  textOf,
  textOrNull,
} from '@shared/apiClient';

type Schemas = components['schemas'];

const SUGGESTION_LIMIT = 8;
const HISTORY_LIMIT = 20;
const SUGGESTION_KINDS: readonly SuggestionKind[] = ['artist', 'track', 'album', 'query', 'other'];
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

function parseSearchPage(value: unknown): SearchPage {
  const at = 'search';
  const fields = fieldsOf(value, at);
  return {
    query: textOf(fields.query, `${at}.query`),
    related: listOrNone(fields.related, `${at}.related`, parseRelatedGroup),
    providers: listOf(fields.providers, `${at}.providers`, parseProviderOutcome),
    offset: numberOf(fields.offset, `${at}.offset`),
    hasMore: flagOf(fields.has_more, `${at}.has_more`),
    total: numberOf(fields.total, `${at}.total`),
    partial: flagOf(fields.partial, `${at}.partial`),
    searchId: textOf(fields.search_id, `${at}.search_id`),
    correctedQuery: textOrNull(fields.corrected_query, `${at}.corrected_query`),
    originalQuery: textOrNull(fields.original_query, `${at}.original_query`),
    topResult: parseTopResult(fields.top_result, `${at}.top_result`),
    sections: listOf(fields.sections, `${at}.sections`, parseSection),
    results: listOf(fields.results, `${at}.results`, parseHit),
  };
}

function parseSuggestion(value: unknown, at: string): Suggestion {
  const fields = fieldsOf(value, at);
  return {
    text: textOf(fields.text, `${at}.text`),
    kind: oneOf(fields.kind, SUGGESTION_KINDS, 'other'),
  };
}

function parseSuggestions(value: unknown): readonly Suggestion[] {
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

function parseHistory(value: unknown): readonly HistoryEntry[] {
  const fields = fieldsOf(value, 'history');
  return listOrNone(fields.items, 'history.items', parseHistoryEntry);
}

export function createHttpSearchPort(client: ApiClient): SearchPort {
  return {
    search: async (request, signal) =>
      parseSearchPage(
        await client.get(
          route('/v1/discovery/search'),
          {
            q: request.q,
            kinds: request.kinds.length === 0 ? undefined : request.kinds.join(','),
            limit: request.limit,
            offset: request.offset > 0 ? request.offset : undefined,
            save_history: 'false',
            search_id: request.searchId ?? undefined,
          },
          signal,
        ),
      ),
    suggest: async (q, signal) =>
      parseSuggestions(
        await client.get(route('/v1/discovery/suggest'), { q, limit: SUGGESTION_LIMIT }, signal),
      ),
    listHistory: async (signal) =>
      parseHistory(
        await client.get(route('/v1/discovery/search-history'), { limit: HISTORY_LIMIT }, signal),
      ),
    recordHistory: async (query) => {
      const body: Schemas['RecordSearchHistoryRequest'] = { query };
      await client.send('POST', route('/v1/discovery/search-history'), body);
    },
    clearHistory: async () => {
      await client.send('DELETE', route('/v1/discovery/search-history'));
    },
    searchUnreleased: (q, signal) => searchUnreleased(client, q, signal),
  };
}
