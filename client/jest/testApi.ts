import { createShowFailure, platformDialogs } from '@shared/ui';
import { testDevice } from '@testing/testDevice';
import {
  TEST_API_BASE,
  createTestApiClient,
  sendTestTelemetry,
  steppingRandom,
  testApiClient,
  testApis,
} from '@testing/testApiClient';
import { testTelemetry } from '@testing/testTelemetry';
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
import type { FeaturePortSet } from '@/mobile/wiring/httpFeaturePorts';

export {
  TEST_API_BASE,
  createTestApiClient,
  sendTestTelemetry,
  steppingRandom,
  testApiClient,
  testApis,
};

export const httpAcquisitionPort = createHttpAcquisitionPort(testApis);
export const httpDetailPort = createHttpDetailPort(testApis, testTelemetry);
export const httpDiscoverPort = createHttpDiscoverPort(testApis);
export const httpFavoritesPort = createHttpFavoritesPort(testApis);
export const httpLibraryPort = createHttpLibraryPort(testApis, {
  showFailure: createShowFailure({ telemetry: testTelemetry, dialogs: platformDialogs }),
  dialogs: platformDialogs,
});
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
export const httpAuthPort = createHttpAuthPort({
  client: testApiClient,
  appVersion: testDevice.appVersion,
});

export function createTestPlaybackHttp(pinned: PinnedAudio) {
  return createPlaybackHttp(pinned, testApis);
}
