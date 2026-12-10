import type { UnreleasedWhere } from '@features/search/core/unreleasedView';
import type { DetailRoute } from '@features/search/core/detailNavigation';
import { useOpenUnreleased } from '@features/search/view/useDetailNavigation';
import { useDetailEntity } from '@features/search/view/useDetailEntity';
import { useUnreleasedTracks } from '@features/search/view/useUnreleasedTracks';
import { toUnreleasedRows, type UnreleasedRowModel } from '@features/search/view/unreleasedRows';

export interface ArtistUnreleasedState {
  rows: readonly UnreleasedRowModel[];
  isLoading: boolean;
  isFailed: boolean;
  retry: () => void;
  openAll: (where: UnreleasedWhere) => void;
}

export function useArtistUnreleased(detailRoute: DetailRoute): ArtistUnreleasedState {
  const artist = useDetailEntity();
  const { tracks, isLoading, isFailed, retry } = useUnreleasedTracks(artist);
  const open = useOpenUnreleased(detailRoute);
  return {
    rows: toUnreleasedRows(tracks, artist),
    isLoading,
    isFailed,
    retry,
    openAll: (where) => open(artist, where),
  };
}
