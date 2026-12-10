import { useQuery } from '@tanstack/react-query';
import type { LyricsRequest, LyricsState } from '@features/playback/core/lyrics';
import { useLyricsPort } from '@features/playback/view/PlayerProvider';

const LYRICS_STALE_MS = 86_400_000;

interface LyricsResult {
  readonly state: LyricsState;
  readonly retry: () => void;
}

export function useLyrics(request: LyricsRequest): LyricsResult {
  const port = useLyricsPort();
  const query = useQuery({
    queryKey: ['playback', 'lyrics', request.title, request.artist],
    queryFn: ({ signal }) => port.get(request, signal),
    enabled: request.title.length > 0,
    staleTime: LYRICS_STALE_MS,
  });
  return {
    state: { loading: query.isLoading, failed: query.isError, lyrics: query.data ?? null },
    retry: () => {
      void query.refetch();
    },
  };
}
