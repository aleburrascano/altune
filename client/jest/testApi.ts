import { createApiClient, systemFetch } from '@shared/apiClient';
import { createTelemetrySender } from '@shared/telemetry';
import { testApiAuth, testExpiry } from '@testing/testServices';
import { createHttpAcquisitionPort } from '@features/acquisition';
import { createHttpDetailPort } from '@features/detail';
import { createHttpDiscoverPort, createHttpFavoritesPort } from '@features/discovery';
import { createHttpLibraryPort } from '@features/library';
import { createHttpOfflinePort } from '@features/offline';
import { createPlaybackHttp } from '@features/player';
import { createHttpPlaylistsPort } from '@features/playlists';
import { createHttpSearchHistoryPort } from '@features/searchHistory';
import { createHttpSettingsPort } from '@features/settings';
import { createHttpAuthPort } from '@features/signIn';
import type { PinnedAudio } from '@features/player';
import { createApis } from '@/mobile/wiring/apis';
import type { FeaturePortSet } from '@/mobile/wiring/httpFeaturePorts';

export const TEST_API_BASE = 'http://127.0.0.1:8000';

const STEP = 0.137;

export function steppingRandom(): () => number {
  let draws = 0;
  return () => {
    draws += 1;
    return (draws * STEP) % 1;
  };
}

export function createTestApiClient() {
  return createApiClient({
    baseUrl: TEST_API_BASE,
    fetch: systemFetch,
    random: steppingRandom(),
    auth: testApiAuth,
    expiry: testExpiry,
  });
}

export const testApiClient = createTestApiClient();

export const testApis = createApis(testApiClient);

export const httpAcquisitionPort = createHttpAcquisitionPort(testApis);
export const httpDetailPort = createHttpDetailPort(testApis);
export const httpDiscoverPort = createHttpDiscoverPort(testApis);
export const httpFavoritesPort = createHttpFavoritesPort(testApis);
export const httpLibraryPort = createHttpLibraryPort(testApis);
export const httpOfflinePort = createHttpOfflinePort(testApis);
export const httpPlaylistsPort = createHttpPlaylistsPort(testApis);
export const httpSearchHistoryPort = createHttpSearchHistoryPort(testApis);
export const httpSettingsPort = createHttpSettingsPort(testApis);
export const httpFeaturePorts: FeaturePortSet = {
  acquisition: httpAcquisitionPort,
  detail: httpDetailPort,
  discover: httpDiscoverPort,
  favorites: httpFavoritesPort,
  library: httpLibraryPort,
  playlists: httpPlaylistsPort,
  searchHistory: httpSearchHistoryPort,
  settings: httpSettingsPort,
};
export const httpAuthPort = createHttpAuthPort({ client: testApiClient });
export const sendTestTelemetry = createTelemetrySender(testApiClient);

export function createTestPlaybackHttp(pinned: PinnedAudio) {
  return createPlaybackHttp(pinned, testApis);
}
