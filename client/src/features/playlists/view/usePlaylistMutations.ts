import { useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';

import { useAppMutation, useOptimisticMutation } from '@shared/query';
import { useSessionLifecycle } from '@shared/session';
import {
  addTracksMutation,
  createAttemptKeys,
  createPlaylistWithTracksMutation,
} from '@features/playlists/view/playlistMutations';
import { usePlaylistsPort } from '@features/playlists/view/PlaylistsProvider';

export function useCreatePlaylistWithTracks() {
  const port = usePlaylistsPort();
  const session = useSessionLifecycle();
  const [createKey] = useState(createAttemptKeys);
  return useAppMutation(createPlaylistWithTracksMutation(session, port, createKey));
}

export function useAddTracksToPlaylist() {
  const port = usePlaylistsPort();
  const queryClient = useQueryClient();
  return useOptimisticMutation(addTracksMutation(port, queryClient));
}
