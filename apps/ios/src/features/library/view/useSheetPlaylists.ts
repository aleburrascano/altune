import { useMemo } from 'react';
import { useQuery } from '@tanstack/react-query';
import { playlistKeys, STALE } from '@shared/query';
import { toPlaylistTile, type PlaylistTileData } from '@features/library/core/libraryRows';
import { usePlaylistsPort } from '@features/library/view/PlaylistsProvider';

const SHEET_PLAYLIST_CAP = 2000;
const NO_PLAYLISTS: readonly PlaylistTileData[] = [];

interface SheetPlaylists {
  playlists: readonly PlaylistTileData[];
  isLoading: boolean;
}

export function useSheetPlaylists(visible: boolean): SheetPlaylists {
  const port = usePlaylistsPort();
  const { data: page, isLoading } = useQuery({
    queryKey: playlistKeys.list,
    queryFn: ({ signal }) => port.getPlaylists({ limit: SHEET_PLAYLIST_CAP }, signal),
    enabled: visible,
    staleTime: STALE.untilEvent,
  });
  const playlists = useMemo(
    () => (page === undefined ? NO_PLAYLISTS : page.items.map(toPlaylistTile)),
    [page],
  );
  return { playlists, isLoading };
}
