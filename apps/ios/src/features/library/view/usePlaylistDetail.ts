import { useQuery } from '@tanstack/react-query';
import type { PlaylistId } from '@shared/catalog';
import { playlistKeys, STALE } from '@shared/query';
import { useLibraryPort } from '@features/library/view/LibraryProvider';
import { useEffect } from 'react';
import { failureLogFields } from '@features/library/core/errors';

export function usePlaylistDetail(playlistId: PlaylistId) {
  const port = useLibraryPort();
  return useQuery({
    queryKey: playlistKeys.detail(playlistId),
    queryFn: ({ signal }) => port.getPlaylist(playlistId, signal),
    staleTime: STALE.untilEvent,
  });
}

export interface PlaylistScreenQuery {
  hasPlaylist: boolean;
  isLoading: boolean;
  error: Error | null;
  refetch: () => void;
}

export function usePlaylistScreenQuery(playlistId: PlaylistId): PlaylistScreenQuery {
  const { data: playlist, isLoading, error, refetch } = usePlaylistDetail(playlistId);
  useLoggedPlaylistDetailFailure(playlistId, error);
  return { hasPlaylist: playlist !== undefined, isLoading, error, refetch: () => void refetch() };
}

export function useLoggedPlaylistDetailFailure(playlistId: PlaylistId, error: Error | null): void {
  const { warn } = useLibraryPort();
  useEffect(() => {
    if (error === null) {
      return;
    }
    warn('[library] playlist detail query failed', {
      playlistId,
      ...failureLogFields(error),
    });
  }, [warn, playlistId, error]);
}
