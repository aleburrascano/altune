import type { MenuAnchor } from '@shared/ui';
import type { TrackId } from '@shared/catalog';
import type { Navigator } from '@shared/navigation';
import type { PlaylistHeroData, TrackRowData } from '@features/library/core/libraryRows';
import type { MenuItems } from '@features/library/view/playlistMenuItems';
import type { usePlaylistRename } from '@features/library/view/usePlaylistRename';
import type { useRetryAcquisition } from '@features/library/view/useRetryAcquisition';
import type { Selection } from '@features/library/view/useSelection';
import type { TrackSelectionOverlayProps } from '@features/library/view/TrackSelectionOverlay';

export interface DetailActions {
  rename: ReturnType<typeof usePlaylistRename>;
  onAddTracks: () => void;
  addVisible: boolean;
  onCloseAdd: () => void;
}

export interface PlaylistDetailModel extends DetailActions {
  router: Navigator;
  hero: PlaylistHeroData;
  playlistName: string;
  rows: readonly TrackRowData[];
  existingTrackIds: readonly TrackId[];
  refreshing: boolean;
  onRefresh: () => void;
  menuItems: MenuItems;
  adding: boolean;
  onAdd: (trackIds: readonly TrackId[]) => void;
  onPlayAll: () => void;
  onShuffle: () => void;
  onPlayTrack: (trackId: TrackId) => void;
  onOpenTrack: (trackId: TrackId) => void;
  onMoreTrack: (trackId: TrackId, anchor: MenuAnchor) => void;
  selection: Selection;
  retry: ReturnType<typeof useRetryAcquisition>;
  playingTrackId: TrackId | null;
  overlay: TrackSelectionOverlayProps;
}
