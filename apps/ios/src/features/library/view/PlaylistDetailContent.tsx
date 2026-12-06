import type { ReactElement } from 'react';
import type { PlaylistId } from '@shared/catalog';
import type { Navigator } from '@shared/navigation';
import { Screen } from '@shared/ui';
import { PlaylistTopBar } from '@features/library/view/PlaylistTopBar';
import { PlaylistTrackList as PlaylistTracks } from '@features/library/view/PlaylistTrackList';
import { AddTracksToPlaylistModal } from '@features/library/view/AddTracksToPlaylistModal';
import { usePlaylistDetailContent } from '@features/library/view/usePlaylistDetailContent';

interface PlaylistDetailContentProps {
  playlistId: PlaylistId;
  router: Navigator;
}

export function PlaylistDetailContent({
  playlistId,
  router,
}: PlaylistDetailContentProps): ReactElement | null {
  const model = usePlaylistDetailContent(playlistId, router);
  if (model === null) return null;
  return (
    <Screen padded={false}>
      <PlaylistTopBar router={model.router} menuItems={model.menuItems} />
      <PlaylistTracks model={model} />
      <AddTracksToPlaylistModal
        visible={model.addVisible}
        playlistName={model.playlistName}
        existingTrackIds={model.existingTrackIds}
        adding={model.adding}
        onAdd={model.onAdd}
        onClose={model.onCloseAdd}
      />
    </Screen>
  );
}
