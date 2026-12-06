import type { DiscoverySuggestion, SearchHistoryItem } from '@shared/catalog';

export interface HistoryEntry {
  key: string;
  query: string;
}

export interface SuggestionRow {
  text: string;
  kind: string;
}

export function toHistoryEntries(items: readonly SearchHistoryItem[]): HistoryEntry[] {
  return items.map((item) => ({ key: item.query_norm, query: item.query }));
}

export function toSuggestionRows(suggestions: readonly DiscoverySuggestion[]): SuggestionRow[] {
  return suggestions.map((suggestion) => ({ text: suggestion.text, kind: suggestion.kind }));
}
