import { useSearchParams } from 'react-router-dom';
import { SEARCH_ID_PARAM } from '@features/search/core/routes';

export function useSearchId(): string | null {
  const [params] = useSearchParams();
  const searchId = params.get(SEARCH_ID_PARAM);
  return searchId === null || searchId === '' ? null : searchId;
}
