import type { Hit } from '@features/search/core/hit';
import type { PlayOrigin } from '@features/search/ports/searchPorts';
import { playableOf } from '@features/search/core/owned';
import { useFavorites } from '@features/search/view/useFavorites';
import { usePlayback } from '@features/search/view/usePlayback';
import { useOpenPlaylistSheet } from '@features/search/view/SearchProvider';
import { useSaveTrack } from '@features/search/view/useSaveTrack';
import { useSearchId } from '@features/search/view/useSearchId';

export interface RowActions {
  canAddToPlaylist(hit: Hit): boolean;
  addToPlaylist(hit: Hit): void;
  isFavorite(hit: Hit): boolean;
  favoriteBusy(hit: Hit): boolean;
  toggleFavorite(hit: Hit): void;
  saveBusy(hit: Hit): boolean;
  save(hit: Hit): void;
  play(hit: Hit): void;
}

export interface RowActionsControl {
  actions: RowActions;
  failure: string | null;
  notice: string | null;
}

interface PlayOrigins {
  readonly searchId: string | null;
}

function originOf(hit: Hit, origins: PlayOrigins): PlayOrigin {
  return {
    ...(origins.searchId === null ? null : { searchId: origins.searchId }),
    ...(hit.resultSignature === null ? null : { resultSignature: hit.resultSignature }),
  };
}

export function useRowActions(searchId: string | null = null): RowActionsControl {
  const favorites = useFavorites();
  const fromAddress = useSearchId();
  const origins = { searchId: searchId ?? fromAddress };
  const saving = useSaveTrack(origins.searchId);
  const playback = usePlayback();
  const openSheet = useOpenPlaylistSheet();
  return {
    actions: {
      canAddToPlaylist: (hit) => hit.kind === 'track' && hit.ownedTrackId !== null,
      addToPlaylist: (hit) => {
        if (hit.ownedTrackId === null) return;
        openSheet({
          trackIds: [hit.ownedTrackId],
          label: hit.subtitle === null ? hit.title : `${hit.title} — ${hit.subtitle}`,
        });
      },
      isFavorite: favorites.isFavorite,
      favoriteBusy: favorites.isBusy,
      toggleFavorite: favorites.toggle,
      saveBusy: saving.isBusy,
      save: saving.save,
      play: (hit) => {
        const origin = originOf(hit, origins);
        const track = playableOf(hit);
        if (track !== null) playback.play({ kind: 'library', tracks: [{ ...track, ...origin }] });
        else if (hit.previewUrl !== null) {
          playback.play({ kind: 'preview', url: hit.previewUrl, title: hit.title, ...origin });
        }
      },
    },
    failure: saving.failure ?? favorites.failure,
    notice: playback.notice,
  };
}
