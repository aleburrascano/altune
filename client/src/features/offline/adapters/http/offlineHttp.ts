import type { AudioApi } from '@shared/apiClient';

import type { OfflinePort } from '@features/offline/ports/ports';

interface OfflinePortDeps {
  audio: Pick<AudioApi, 'fetchAudioUrls'>;
}

export function createHttpOfflinePort({ audio }: OfflinePortDeps): OfflinePort {
  const { fetchAudioUrls } = audio;
  return {
    fetchAudioUrls: (trackIds) => fetchAudioUrls(trackIds),
  };
}
