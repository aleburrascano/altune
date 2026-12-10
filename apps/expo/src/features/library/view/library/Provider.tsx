import { createContext, use, type ReactElement, type ReactNode } from 'react';

import type { PlaybackState } from '@shared/catalog';
import type { LibraryAcquisition } from '@features/library/core/acquisitionSlot';
import type { LibraryOfflineSlot } from '@features/library/core/offlineTypes';
import type { LibraryQueueControls } from '@features/library/core/queueTypes';
import type { LibraryPort } from '@features/library/ports/ports';
import type { LibraryPlaylists } from '@features/library/view/library/playlists';

interface LibraryDeps {
  port: LibraryPort;
  playlists: LibraryPlaylists;
  offline: LibraryOfflineSlot;
  acquisition: LibraryAcquisition;
}

const LibraryContext = createContext<LibraryDeps | null>(null);
const LibraryPlaybackContext = createContext<PlaybackState | null>(null);
const LibraryQueueContext = createContext<LibraryQueueControls | null>(null);

interface LibraryProviderProps extends LibraryDeps {
  children: ReactNode;
}

export function LibraryProvider({
  port,
  playlists,
  offline,
  acquisition,
  children,
}: LibraryProviderProps): ReactElement {
  const deps = { port, playlists, offline, acquisition };
  return <LibraryContext.Provider value={deps}>{children}</LibraryContext.Provider>;
}

interface LibraryPlaybackProviderProps {
  playback: PlaybackState;
  queue: LibraryQueueControls;
  children: ReactNode;
}

export function LibraryPlaybackProvider({
  playback,
  queue,
  children,
}: LibraryPlaybackProviderProps): ReactElement {
  return (
    <LibraryPlaybackContext.Provider value={playback}>
      <LibraryQueueContext.Provider value={queue}>{children}</LibraryQueueContext.Provider>
    </LibraryPlaybackContext.Provider>
  );
}

function useLibraryDeps(): LibraryDeps {
  const deps = use(LibraryContext);
  if (deps === null) throw new Error('no library port provided: mount LibraryProvider');
  return deps;
}

export function useLibraryPort(): LibraryPort {
  return useLibraryDeps().port;
}

export function useLibraryPlaylists(): LibraryPlaylists {
  return useLibraryDeps().playlists;
}

export function useLibraryAcquisition(): LibraryAcquisition {
  return useLibraryDeps().acquisition;
}

export function useLibraryPlayback(): PlaybackState {
  const playback = use(LibraryPlaybackContext);
  if (playback === null) throw new Error('no library playback provided: mount LibraryProvider');
  return playback;
}

export function useLibraryQueuePlayback(): LibraryQueueControls {
  const queue = use(LibraryQueueContext);
  if (queue === null) throw new Error('no library queue provided: mount LibraryProvider');
  return queue;
}

export function useLibraryOfflineSlot(): LibraryOfflineSlot {
  return useLibraryDeps().offline;
}
