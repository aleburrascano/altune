import {
  committableQuery,
  isSearchableQuery,
  MIN_QUERY_LENGTH,
} from '@features/search/core/searchQuery';
import { useRecordSearch } from '@features/search/view/useQueryHistory';
import { strings } from '@generated/strings';
import { usePerformAction } from '@shared/actions';
import { beginSearchSubmitted, holdStarted, useTelemetry } from '@shared/telemetry';

export const TOO_SHORT_HINT = strings.library.search.short.body({ count: MIN_QUERY_LENGTH });

export function tooShortHint(raw: string): string | null {
  const typed = committableQuery(raw);
  return typed !== '' && !isSearchableQuery(typed) ? TOO_SHORT_HINT : null;
}

export function useSubmitSearch(): (raw: string) => string | null {
  const record = useRecordSearch();
  const perform = usePerformAction();
  const telemetry = useTelemetry();
  return (raw) => {
    const query = committableQuery(raw);
    if (!isSearchableQuery(query)) return null;
    record(query);
    perform(
      'discover.query.submit',
      holdStarted(telemetry, beginSearchSubmitted(telemetry.journeyEnv), query),
    );
    return query;
  };
}
