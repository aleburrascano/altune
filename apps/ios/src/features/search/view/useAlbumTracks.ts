import { useQuery } from '@tanstack/react-query';
import type { DiscoveryResult, DiscoverySource } from '@shared/catalog';
import { sourceIdList } from '@shared/catalog';
import { detailKeys, STALE } from '@shared/query';

import {
  contentFailure,
  DETAIL_LIST_CAP,
  type ContentFailure,
} from '@features/search/core/contentStatus';
import { fetchTallyingOutcome } from '@features/search/core/detailHealth';
import { useDetailPort } from '@features/search/view/DetailProvider';
import { useContentFetchRetry } from '@features/search/view/useContentFetchRetry';

const NO_TRACKS: readonly DiscoveryResult[] = [];

interface UseAlbumTracksParams {
  provider: string;
  externalId: string;
  albumTitle?: string;
  albumArtist?: string | undefined;
  allSources?: readonly DiscoverySource[];
  enabled?: boolean;
}

interface UseAlbumTracksReturn {
  tracks: readonly DiscoveryResult[];
  isLoading: boolean;
  isError: boolean;
  failure: ContentFailure | null;
  refetch: () => void;
}

export function useAlbumTracks({
  provider,
  externalId,
  albumTitle,
  albumArtist,
  allSources,
  enabled = true,
}: UseAlbumTracksParams): UseAlbumTracksReturn {
  const mbExternalId = allSources?.find((s) => s.provider === 'musicbrainz')?.external_id;
  const port = useDetailPort();
  const retry = useContentFetchRetry();

  const {
    data: response,
    isLoading,
    isError,
    error,
    refetch,
  } = useQuery({
    queryKey: detailKeys.albumTracks(
      provider,
      externalId,
      mbExternalId,
      allSources ? sourceIdList(allSources) : undefined,
    ),
    queryFn: ({ signal }) =>
      fetchTallyingOutcome(port.health, 'album_tracks', () =>
        port.getAlbumTracks({
          provider,
          externalId,
          limit: DETAIL_LIST_CAP,
          albumTitle,
          albumArtist,
          mbExternalId,
          knownIds: allSources,
          signal,
        }),
      ),
    enabled,
    staleTime: STALE.halfHour,
    retry,
  });

  const failure = contentFailure(isError, error, response);

  return {
    tracks: response?.items ?? NO_TRACKS,
    isLoading,
    isError: failure !== null,
    failure,
    refetch: () => void refetch(),
  };
}
