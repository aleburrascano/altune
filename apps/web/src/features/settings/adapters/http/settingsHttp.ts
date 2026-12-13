import type { BackfillPage, SettingsPort } from '@features/settings/ports/settingsPorts';
import type { ApiClient } from '@shared/apiClient';
import { fieldsOf, flagOf, numberOf, route } from '@shared/apiClient';

function parseBackfillPage(value: unknown): BackfillPage {
  const fields = fieldsOf(value, 'featured-backfill');
  return {
    scanned: numberOf(fields.scanned, 'featured-backfill.scanned'),
    updated: numberOf(fields.updated, 'featured-backfill.updated'),
    failed: numberOf(fields.failed, 'featured-backfill.failed'),
    truncated: flagOf(fields.truncated, 'featured-backfill.truncated'),
    nextOffset: numberOf(fields.next_offset, 'featured-backfill.next_offset'),
  };
}

export function createHttpSettingsPort(client: ApiClient): SettingsPort {
  return {
    backfillFeatured: async (offset) => {
      const backfill = route('/v1/tracks/featured-backfill');
      const path = offset > 0 ? `${backfill}?offset=${String(offset)}` : backfill;
      return parseBackfillPage(await client.send('POST', path));
    },
    clearSearchHistory: async () => {
      await client.send('DELETE', route('/v1/discovery/search-history'));
    },
  };
}
