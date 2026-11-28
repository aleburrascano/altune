import {
  searchDiscovery,
  getAlbumTracks,
  getArtistContent,
  getDeezerEnrichment,
  getEnrichment,
  getRelatedTracks,
  getUnreleasedTracks,
  getLibraryAlbums,
  createTrack,
  getTracks,
} from '@shared/apiClient';
import { warn } from '@shared/log';
import { createHealthTally } from '@shared/telemetry';
import { HEALTH_KEYS } from '@features/detail/core/detailHealth';
import {
  toAlbumsPage,
  toArtistContent,
  toContentFetch,
  toDeezerEnrichment,
  toEnrichment,
  toUnreleasedTracks,
} from '@features/detail/adapters/http/mapping';
import type { DetailPort } from '@features/detail/ports/ports';

const health = createHealthTally({
  eventType: 'detail_health',
  keys: HEALTH_KEYS,
  onFlushFailure: (error: unknown) => {
    warn('[detail] health flush failed', { error });
  },
});

export const httpDetailPort: DetailPort = {
  health,
  searchDiscovery: (...args) => searchDiscovery(...args),
  getEnrichment: async (...args) => toEnrichment(await getEnrichment(...args)),
  getDeezerEnrichment: async (...args) => toDeezerEnrichment(await getDeezerEnrichment(...args)),
  getAlbumTracks: async (...args) => toContentFetch(await getAlbumTracks(...args)),
  getRelatedTracks: async (...args) => toContentFetch(await getRelatedTracks(...args)),
  getArtistContent: async (...args) => toArtistContent(await getArtistContent(...args)),
  getUnreleasedTracks: async (...args) => toUnreleasedTracks(await getUnreleasedTracks(...args)),
  createTrack: (...args) => createTrack(...args),
  getTracks: (...args) => getTracks(...args),
  getLibraryAlbums: async (...args) => toAlbumsPage(await getLibraryAlbums(...args)),
  warn: (message, detail) => warn(message, detail),
};
