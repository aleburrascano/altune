import type { ReactElement, ReactNode } from 'react';

import { useNavigator, type Navigator } from '@shared/navigation';
import {
  PlayerProvider,
  createTrackPlayerPlayback,
  type NativeSession,
  type PlaybackPort,
  type PlayerNavigation,
  type PlayerQueue,
  type PlayerStores,
} from '@features/playback';

function playerNavigationOver(router: Navigator): PlayerNavigation {
  return {
    openPlayer: () => {
      router.push('/player');
    },
    openLyrics: () => {
      router.push('/player/lyrics');
    },
    openQueue: () => {
      router.push('/player/queue');
    },
    close: () => {
      router.back();
    },
  };
}

interface PlayerNavigationBridgeProps {
  port: PlaybackPort;
  session: NativeSession;
  stores: PlayerStores;
  queue: PlayerQueue;
  children: ReactNode;
}

export function PlayerNavigationBridge({
  port,
  session,
  stores,
  queue,
  children,
}: PlayerNavigationBridgeProps): ReactElement {
  const router = useNavigator();
  const navigation = playerNavigationOver(router);
  const native = createTrackPlayerPlayback(session, queue.store);
  return (
    <PlayerProvider
      port={port}
      native={native}
      navigation={navigation}
      stores={stores}
      queue={queue}
    >
      {children}
    </PlayerProvider>
  );
}
