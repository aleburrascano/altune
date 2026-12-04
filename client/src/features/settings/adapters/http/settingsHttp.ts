import type { TracksApi } from '@shared/apiClient';

import { toBackfillFeaturedResult } from '@features/settings/adapters/http/mapping';
import type { SettingsPort } from '@features/settings/ports/ports';

interface SettingsPortDeps {
  tracks: Pick<TracksApi, 'backfillFeaturedArtists'>;
}

export function createHttpSettingsPort({ tracks }: SettingsPortDeps): SettingsPort {
  const { backfillFeaturedArtists } = tracks;
  return {
    backfillFeaturedArtists: async (offset) =>
      toBackfillFeaturedResult(await backfillFeaturedArtists(offset)),
  };
}
