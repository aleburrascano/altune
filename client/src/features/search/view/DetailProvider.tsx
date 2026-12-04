import {
  createContext,
  createElement,
  use,
  type ComponentType,
  type ReactElement,
  type ReactNode,
} from 'react';

import type { TrackId, TrackPlayback } from '@shared/catalog';
import type { DetailAcquisition } from '@features/search/core/acquisitionSlot';
import type { DetailQueueControls } from '@features/search/core/queueTypes';
import type { DetailPort } from '@features/search/ports/detailPorts';

export interface PlaylistSheetViewProps {
  visible: boolean;
  label: string;
  resolveTrackIds: () => Promise<TrackId[]>;
  onClose: () => void;
}

type PlaylistSheetView = ComponentType<PlaylistSheetViewProps>;

interface DetailDeps {
  port: DetailPort;
  playlistSheet: PlaylistSheetView;
  acquisition: DetailAcquisition;
}

const DetailContext = createContext<DetailDeps | null>(null);
const DetailPlaybackContext = createContext<TrackPlayback | null>(null);
const DetailQueueContext = createContext<DetailQueueControls | null>(null);

interface DetailProviderProps extends DetailDeps {
  children: ReactNode;
}

export function DetailProvider({
  port,
  playlistSheet,
  acquisition,
  children,
}: DetailProviderProps): ReactElement {
  const deps = { port, playlistSheet, acquisition };
  return <DetailContext.Provider value={deps}>{children}</DetailContext.Provider>;
}

interface DetailPlaybackProviderProps {
  playback: TrackPlayback;
  queue: DetailQueueControls;
  children: ReactNode;
}

export function DetailPlaybackProvider({
  playback,
  queue,
  children,
}: DetailPlaybackProviderProps): ReactElement {
  return (
    <DetailPlaybackContext.Provider value={playback}>
      <DetailQueueContext.Provider value={queue}>{children}</DetailQueueContext.Provider>
    </DetailPlaybackContext.Provider>
  );
}

function useDetailDeps(): DetailDeps {
  const deps = use(DetailContext);
  if (deps === null) throw new Error('no detail port provided: mount DetailProvider');
  return deps;
}

export function useDetailPort(): DetailPort {
  return useDetailDeps().port;
}

export function useDetailAcquisition(): DetailAcquisition {
  return useDetailDeps().acquisition;
}

export function useDetailPlayback(): TrackPlayback {
  const playback = use(DetailPlaybackContext);
  if (playback === null) throw new Error('no detail playback provided: mount DetailProvider');
  return playback;
}

export function useDetailQueuePlayback(): DetailQueueControls {
  const queue = use(DetailQueueContext);
  if (queue === null) throw new Error('no detail queue provided: mount DetailProvider');
  return queue;
}

export function PlaylistSheetSlot(props: PlaylistSheetViewProps): ReactElement {
  return createElement(useDetailDeps().playlistSheet, props);
}
