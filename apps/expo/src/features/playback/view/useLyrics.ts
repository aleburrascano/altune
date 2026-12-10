import { useQuery } from '@tanstack/react-query';

import { usePlaybackPort } from '@features/playback/view/PlayerProvider';
import { discoveryKeys, STALE } from '@shared/query';

interface LyricsTrack {
  title: string;
  artist: string;
}

export function useLyrics(track: LyricsTrack | null) {
  const port = usePlaybackPort();
  const title = track?.title ?? '';
  const artist = track?.artist ?? '';
  return useQuery({
    queryKey: discoveryKeys.lyrics(title, artist),
    queryFn: ({ signal }) => port.getLyrics({ title, subtitle: artist }, signal),
    enabled: title.length > 0,
    staleTime: STALE.day,
  });
}
