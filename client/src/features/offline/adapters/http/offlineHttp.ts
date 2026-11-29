import { fetchAudioUrls } from '@shared/apiClient';

import type { OfflinePort } from '@features/offline/ports/ports';

export const httpOfflinePort: OfflinePort = {
  fetchAudioUrls: (trackIds) => fetchAudioUrls(trackIds),
};
