import type { QueryClient } from '@tanstack/react-query';
import type { ApiClient } from '@shared/apiClient';
import { libraryKeys } from '@features/library';
import { searchKeys } from '@features/search';
import { createHttpSettingsPort } from '@features/settings';
import type { SettingsPorts } from '@features/settings';

export function createSettingsPorts(client: ApiClient, queries: QueryClient): SettingsPorts {
  return {
    settings: createHttpSettingsPort(client),
    libraryChanged: () => {
      void queries.invalidateQueries({ queryKey: libraryKeys.all });
    },
    historyCleared: () => {
      void queries.invalidateQueries({ queryKey: searchKeys.history });
    },
  };
}
