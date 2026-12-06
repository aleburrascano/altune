import type { DiscoveryApi, EnrichmentApi, LibraryApi, TracksApi } from '@shared/apiClient';
import { warn } from '@shared/log';
import { createHealthTally, type Telemetry } from '@shared/telemetry';
import { HEALTH_KEYS } from '@features/search/core/detailHealth';
import {
  toAlbumsPage,
  toArtistContent,
  toContentFetch,
  toDeezerEnrichment,
  toEnrichment,
  toUnreleasedTracks,
} from '@features/search/adapters/http/detailMapping';
import type { DetailPort } from '@features/search/ports/detailPorts';

interface DetailHttpDeps {
  discovery: Pick<DiscoveryApi, 'searchDiscovery'>;
  enrichment: EnrichmentApi;
  library: Pick<LibraryApi, 'getLibraryAlbums'>;
  tracks: Pick<TracksApi, 'createTrack' | 'getTracks'>;
}

export function createHttpDetailPort(
  { discovery, enrichment, library, tracks }: DetailHttpDeps,
  telemetry: Pick<Telemetry, 'recordEvent' | 'onBackground'>,
): DetailPort {
  const { searchDiscovery } = discovery;
  const {
    getAlbumTracks,
    getArtistContent,
    getDeezerEnrichment,
    getEnrichment,
    getRelatedTracks,
    getUnreleasedTracks,
  } = enrichment;
  const { getLibraryAlbums } = library;
  const { createTrack, getTracks } = tracks;
  const health = createHealthTally({
    telemetry,
    eventType: 'search_detail_health',
    keys: HEALTH_KEYS,
    onFlushFailure: (error: unknown) => {
      warn('[detail] health flush failed', { error });
    },
  });

  return {
    health,
    searchDiscovery: (...args) => searchDiscovery(...args),
    getEnrichment: async (...args) => toEnrichment(await getEnrichment(...args)),
    getDeezerEnrichment: async (...args) => toDeezerEnrichment(await getDeezerEnrichment(...args)),
    getAlbumTracks: async (...args) => toContentFetch(await getAlbumTracks(...args)),
    getRelatedTracks: async (...args) => toContentFetch(await getRelatedTracks(...args)),
    getArtistContent: async (...args) => toArtistContent(await getArtistContent(...args)),
    getUnreleasedTracks: async (...args) => toUnreleasedTracks(await getUnreleasedTracks(...args)),
    createTrack: (body) => createTrack(body),
    getTracks: (...args) => getTracks(...args),
    getLibraryAlbums: async (...args) => toAlbumsPage(await getLibraryAlbums(...args)),
    warn: (message, detail) => warn(message, detail),
  };
}
