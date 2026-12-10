import { useRef, useState } from 'react';
import type { PlaylistId } from '@shared/catalog';
import { useOptimisticMutation } from '@shared/query';
import { useLibraryPlaylists } from '@features/library/view/library/Provider';

interface PlaylistRenameState {
  isEditing: boolean;
  editName: string;
  setEditName: (name: string) => void;
  startEditing: () => void;
  confirmRename: () => void;
}

export function usePlaylistRename(
  playlistId: PlaylistId,
  currentName: string | undefined,
): PlaylistRenameState {
  const [isEditing, setIsEditing] = useState(false);
  const [editName, setEditName] = useState('');
  const renameMut = useOptimisticMutation(useLibraryPlaylists().renameMutation(playlistId));
  const inFlight = useRef(false);

  function startEditing(): void {
    if (currentName === undefined) return;
    setEditName(currentName);
    setIsEditing(true);
  }

  function confirmRename(): void {
    if (inFlight.current) return;
    const trimmed = editName.trim();
    if (trimmed.length === 0 || trimmed === currentName) {
      setIsEditing(false);
      return;
    }
    inFlight.current = true;
    renameMut.mutate(trimmed, {
      onSettled: () => {
        inFlight.current = false;
        setIsEditing(false);
      },
    });
  }

  return { isEditing, editName, setEditName, startEditing, confirmRename };
}
