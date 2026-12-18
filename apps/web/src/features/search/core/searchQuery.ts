export type SuggestionKind = 'artist' | 'track' | 'album' | 'query' | 'other';

export interface Suggestion {
  readonly text: string;
  readonly kind: SuggestionKind;
}

export interface HistoryEntry {
  readonly query: string;
  readonly executedAt: string;
}

export const MIN_QUERY_LENGTH = 2;

export const MAX_QUERY_LENGTH = 200;

const MAX_QUERY_WORDS = 32;

const WHITESPACE_RUN = /\s+/g;

const WORD_PATTERN = /\S+/g;

function collapseSpaces(raw: string): string {
  return raw.trim().replace(WHITESPACE_RUN, ' ');
}

export function isSearchableQuery(text: string): boolean {
  return text.trim().length >= MIN_QUERY_LENGTH;
}

function limitWords(text: string): string {
  const words = [...text.matchAll(WORD_PATTERN)];
  const last = words[MAX_QUERY_WORDS - 1];
  if (words.length <= MAX_QUERY_WORDS || last === undefined) return text;
  return text.slice(0, last.index + last[0].length);
}

function limitCodePoints(text: string): string {
  if (text.length <= MAX_QUERY_LENGTH) return text;
  return Array.from(text).slice(0, MAX_QUERY_LENGTH).join('');
}

export function committableQuery(raw: string): string {
  return collapseSpaces(limitCodePoints(limitWords(raw)));
}
