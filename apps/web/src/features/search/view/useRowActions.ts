import { playlistLabel } from '@features/search/core/display';
import type { Hit } from '@features/search/core/hit';
import type { PlayOrigin } from '@features/search/core/owned';
import { playableOf } from '@features/search/core/owned';
import { useOpenPlaylistSheet } from '@features/search/view/SearchProvider';
import type { FailedAction } from '@features/search/view/useFailedActions';
import { useFavorites } from '@features/search/view/useFavorites';
import { useOriginId } from '@features/search/view/useOriginId';
import { usePlayback } from '@features/search/view/usePlayback';
import { useSaveTrack } from '@features/search/view/useSaveTrack';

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
  failed: readonly FailedAction[];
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
  const fromAddress = useOriginId();
  const origins = { searchId: searchId ?? fromAddress };
  const saving = useSaveTrack(origins.searchId, 'catalogue');
  const playback = usePlayback();
  const openSheet = useOpenPlaylistSheet();
  return {
    actions: {
      canAddToPlaylist: (hit) => hit.kind === 'track' && hit.ownedTrackId !== null,
      addToPlaylist: (hit) => {
        if (hit.ownedTrackId === null) return;
        openSheet({
          trackIds: [hit.ownedTrackId],
          label: playlistLabel(hit.title, hit.subtitle),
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
    failed: [
      ...saving.failed.map((action) => ({ ...action, key: `save:${action.key}` })),
      ...favorites.failed.map((action) => ({ ...action, key: `favorite:${action.key}` })),
    ],
    notice: playback.notice,
  };
}
