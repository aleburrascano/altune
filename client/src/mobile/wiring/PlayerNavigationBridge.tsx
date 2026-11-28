import { useMemo, type ReactElement, type ReactNode } from 'react';

import { useNavigator, type Navigator } from '@shared/navigation';
import {
  PlayerProvider,
  trackPlayerPlayback,
  type PlayerNavigation,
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
  children: ReactNode;
}

export function PlayerNavigationBridge({
  stores,
  children,
}: PlayerNavigationBridgeProps): ReactElement {
  const router = useNavigator();
  const navigation = useMemo(() => playerNavigationOver(router), [router]);
  return (
    <PlayerProvider native={trackPlayerPlayback} navigation={navigation} stores={stores}>
      {children}{' '}
    </PlayerProvider>
  );
}
