import { parseFoundPage } from '@features/search/adapters/http/findReader';
import { searchUnreleased } from '@features/search/adapters/http/unreleasedHttp';
import type { HistoryEntry, Suggestion, SuggestionKind } from '@features/search/core/searchQuery';
import type { SearchPort } from '@features/search/ports/searchPorts';
import type { components } from '@generated/wire.generated';
import type { ApiClient } from '@shared/apiClient';
import { fieldsOf, listOrNone, oneOf, route, textOf } from '@shared/apiClient';

type Schemas = components['schemas'];

const SUGGESTION_LIMIT = 8;
const HISTORY_LIMIT = 20;
const SUGGESTION_KINDS: readonly SuggestionKind[] = ['artist', 'track', 'album', 'query', 'other'];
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
      parseFoundPage(
        await client.get(route('/v1/search'), { q: request.q }, signal),
        request.kinds,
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
