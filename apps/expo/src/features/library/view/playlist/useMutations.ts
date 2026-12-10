import { useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';

import { useAppMutation, useOptimisticMutation } from '@shared/query';
import { useSessionLifecycle } from '@shared/session';
import { useShowFailure } from '@shared/ui';
import {
  addTracksMutation,
  createAttemptKeys,
  createPlaylistWithTracksMutation,
} from '@features/library/view/playlist/mutations';
import { usePlaylistsPort } from '@features/library/view/playlists/Provider';

export function useCreatePlaylistWithTracks() {
  const port = usePlaylistsPort();
  const session = useSessionLifecycle();
  const showFailure = useShowFailure();
  const [createKey] = useState(createAttemptKeys);
  return useAppMutation(createPlaylistWithTracksMutation(session, port, createKey, showFailure));
}

export function useAddTracksToPlaylist() {
  const port = usePlaylistsPort();
  const queryClient = useQueryClient();
  const showFailure = useShowFailure();
  return useOptimisticMutation(addTracksMutation(port, queryClient, showFailure));
}
