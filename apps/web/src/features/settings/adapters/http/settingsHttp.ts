import { fieldsOf, flagOf, numberOf } from '@shared/apiClient';
import type { ApiClient } from '@shared/apiClient';
import type { BackfillPage, SettingsPort } from '@features/settings/ports/settingsPorts';

const BACKFILL = '/v1/tracks/featured-backfill';
const SEARCH_HISTORY = '/v1/discovery/search-history';

function parseBackfillPage(value: unknown): BackfillPage {
  const fields = fieldsOf(value, 'featured-backfill');
  return {
    scanned: numberOf(fields['scanned'], 'featured-backfill.scanned'),
    updated: numberOf(fields['updated'], 'featured-backfill.updated'),
    truncated: flagOf(fields['truncated'], 'featured-backfill.truncated'),
    nextOffset: numberOf(fields['next_offset'], 'featured-backfill.next_offset'),
  };
}

export function createHttpSettingsPort(client: ApiClient): SettingsPort {
  return {
    backfillFeatured: async (offset) => {
      const path = offset > 0 ? `${BACKFILL}?offset=${String(offset)}` : BACKFILL;
      return parseBackfillPage(await client.send('POST', path));
    },
    clearSearchHistory: async () => {
      await client.send('DELETE', SEARCH_HISTORY);
    },
  };
}
