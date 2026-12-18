import { QUERY_PARAM } from '@features/search/core/routes';
import { committableQuery } from '@features/search/core/searchQuery';
import { useSearchParams } from 'react-router-dom';

export function useAddressQuery(): string {
  const [params] = useSearchParams();
  return committableQuery(params.get(QUERY_PARAM) ?? '');
}
