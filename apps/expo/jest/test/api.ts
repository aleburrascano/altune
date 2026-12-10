import { createShowFailure, platformDialogs } from '@shared/ui';
import { testDevice } from '@testing/test/device';
import {
  TEST_API_BASE,
  createTestApiClient,
  sendTestTelemetry,
  steppingRandom,
  testApiClient,
  testApis,
} from '@testing/test/apiClient';
import { testTelemetry } from '@testing/test/telemetry';
import { createHttpAcquisitionPort } from '@features/download';
import { createHttpDetailPort } from '@features/search';
import { createHttpDiscoverPort, createHttpFavoritesPort } from '@features/search';
import { createHttpLibraryPort } from '@features/library';
import { createHttpOfflinePort } from '@features/offline';
import { createPlaybackHttp } from '@features/playback';
import { createHttpPlaylistsPort } from '@features/library';
import { createHttpSearchHistoryPort } from '@features/search';
import { createHttpSettingsPort } from '@features/settings';
import { createHttpAuthPort } from '@features/account';
import type { PinnedAudio } from '@features/playback';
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
