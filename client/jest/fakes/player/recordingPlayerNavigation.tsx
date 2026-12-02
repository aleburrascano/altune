import type { PropsWithChildren, ReactElement } from 'react';

import {
  PlayerProvider,
  createPlayerStores,
  createTrackPlayerPlayback,
  type PlayerNavigation,
} from '@features/player';
import { testPlayerQueue, testQueue } from '@testing/fakes/queue/testQueue';

type NavigationStep = 'player' | 'lyrics' | 'queue' | 'close';

export type RecordingPlayerNavigation = {
  navigation: PlayerNavigation;
  steps: NavigationStep[];
  wrapper: (props: PropsWithChildren) => ReactElement;
};

export function createRecordingPlayerNavigation(): RecordingPlayerNavigation {
  const steps: NavigationStep[] = [];
  const stores = createPlayerStores();
  const navigation: PlayerNavigation = {
    openPlayer: () => {
      steps.push('player');
    },
    openLyrics: () => {
      steps.push('lyrics');
    },
    openQueue: () => {
      steps.push('queue');
    },
    close: () => {
      steps.push('close');
    },
  };
  function wrapper({ children }: PropsWithChildren): ReactElement {
    return (
      <PlayerProvider
        native={createTrackPlayerPlayback(testQueue)}
        navigation={navigation}
        stores={stores}
        queue={testPlayerQueue}
      >
        {children}
      </PlayerProvider>
    );
  }
  return { navigation, steps, wrapper };
}
