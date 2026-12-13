export const SEARCH_PATH = '/search';

export const SEARCH_QUERY_PARAM = 'q';

export function searchPath(query: string): string {
  const text = new URLSearchParams({ [SEARCH_QUERY_PARAM]: query }).toString();
  return query === '' ? SEARCH_PATH : `${SEARCH_PATH}?${text}`;
}
