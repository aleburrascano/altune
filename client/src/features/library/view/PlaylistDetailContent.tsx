import { useState, type ReactElement, type ComponentProps } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useOptimisticMutation } from '@shared/query';
import type { TrackId } from '@shared/catalog';
import { Screen } from '@shared/ui';
import { usePlaylistRename } from '@features/library/view/usePlaylistRename';
import type {
  ContentProps,
  DetailActions,
  DetailProps,
} from '@features/library/view/playlistDetailTypes';
import { PlaylistTopBar } from '@features/library/view/PlaylistTopBar';
import { PlaylistTrackList as PlaylistTracks } from '@features/library/view/PlaylistTrackList';
import { useLibraryPlaylists } from '@features/library/view/LibraryProvider';
import { AddTracksToPlaylistModal } from '@features/library/view/AddTracksToPlaylistModal';

export type { ContentProps } from '@features/library/view/playlistDetailTypes';

function usePlaylistDetailActions(props: ContentProps): DetailActions {
  const [addVisible, setAddVisible] = useState(false);
  return {
    rename: usePlaylistRename(props.playlistId, props.playlist.name),
    onAddTracks: () => setAddVisible(true),
    onCloseAdd: () => setAddVisible(false),
    addVisible,
  };
}

export function PlaylistDetailContent(props: ContentProps): ReactElement {
  const actions = usePlaylistDetailActions(props);
  return (
    <Screen padded={false}>
      <PlaylistTopBar {...props} {...actions} />
      <PlaylistTracks {...props} {...actions} />
      <PlaylistAddTracks {...props} {...actions} />
    </Screen>
  );
}

type ModalProps = ComponentProps<typeof AddTracksToPlaylistModal>;

function useAddTracks(props: DetailProps): Pick<ModalProps, 'adding' | 'onAdd'> {
  const queryClient = useQueryClient();
  const addMut = useOptimisticMutation(useLibraryPlaylists().addTracksMutation(queryClient));
  const { playlistId, onCloseAdd } = props;
  function onAdd(trackIds: readonly TrackId[]): void {
    addMut.mutate({ playlistId, trackIds }, { onSuccess: onCloseAdd });
  }
  return { adding: addMut.isPending, onAdd };
}

function addModalProps(props: DetailProps): Omit<ModalProps, 'adding' | 'onAdd'> {
  return {
    visible: props.addVisible,
    playlistName: props.playlist.name,
    existingTrackIds: props.playlist.tracks.map((t) => t.id),
    onClose: props.onCloseAdd,
  };
}

function PlaylistAddTracks(props: DetailProps): ReactElement {
  const add = useAddTracks(props);
  return <AddTracksToPlaylistModal {...addModalProps(props)} {...add} />;
}
