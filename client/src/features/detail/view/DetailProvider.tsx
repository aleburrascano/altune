import {
  createContext,
  createElement,
  use,
  useMemo,
  type ComponentType,
  type ReactElement,
  type ReactNode,
} from 'react';

import type { QueuePlaybackControls, TrackId, TrackPlayback } from '@shared/catalog';
import type { DetailAcquisition } from '@features/detail/core/acquisitionSlot';
import type { DetailPort } from '@features/detail/ports/ports';

export interface PlaylistSheetViewProps {
  visible: boolean;
  label: string;
  resolveTrackIds: () => Promise<TrackId[]>;
  onClose: () => void;
}

type PlaylistSheetView = ComponentType<PlaylistSheetViewProps>;

export interface DetailPlayer {
  usePlayback: () => TrackPlayback;
  useQueuePlayback: () => QueuePlaybackControls;
}

type DetailDeps = {
  port: DetailPort;
  playlistSheet: PlaylistSheetView;
  acquisition: DetailAcquisition;
  player: DetailPlayer;
};

const DetailContext = createContext<DetailDeps | null>(null);

interface DetailProviderProps extends DetailDeps {
  children: ReactNode;
}

export function DetailProvider({
  port,
  playlistSheet,
  acquisition,
  player,
  children,
}: DetailProviderProps): ReactElement {
  const deps = useMemo(
    () => ({ port, playlistSheet, acquisition, player }),
    [port, playlistSheet, acquisition, player],
  );
  return <DetailContext.Provider value={deps}>{children}</DetailContext.Provider>;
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
  return useDetailDeps().player.usePlayback();
}

export function useDetailQueuePlayback(): QueuePlaybackControls {
  return useDetailDeps().player.useQueuePlayback();
}

export function PlaylistSheetSlot(props: PlaylistSheetViewProps): ReactElement {
  return createElement(useDetailDeps().playlistSheet, props);
}
