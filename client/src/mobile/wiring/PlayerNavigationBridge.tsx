import { useMemo, type ReactElement, type ReactNode } from 'react';

import { useNavigator, type Navigator } from '@shared/navigation';
import {
  PlayerProvider,
  createTrackPlayerPlayback,
  type PlayerNavigation,
  type PlayerQueue,
  type PlayerStores,
} from '@features/player';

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
  stores: PlayerStores;
  queue: PlayerQueue;
  children: ReactNode;
}

export function PlayerNavigationBridge({
  stores,
  queue,
  children,
}: PlayerNavigationBridgeProps): ReactElement {
  const router = useNavigator();
  const navigation = useMemo(() => playerNavigationOver(router), [router]);
  const native = useMemo(() => createTrackPlayerPlayback(queue.store), [queue]);
  return (
    <PlayerProvider native={native} navigation={navigation} stores={stores} queue={queue}>
      {children}
    </PlayerProvider>
  );
}
