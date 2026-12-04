import type { PropsWithChildren, ReactElement } from 'react';

import {
  PlayerProvider,
  createNativeSession,
  createPlayerStores,
  createTrackPlayerPlayback,
  type PlayerNavigation,
} from '@features/player';
import { createTestPlaybackHttp } from '@testing/testApi';
import { testPlayerQueue, testQueue } from '@testing/fakes/queue/testQueue';

type NavigationStep = 'player' | 'lyrics' | 'queue' | 'close';

export interface RecordingPlayerNavigation {
  navigation: PlayerNavigation;
  steps: NavigationStep[];
  wrapper: (props: PropsWithChildren) => ReactElement;
}

export function createRecordingPlayerNavigation(): RecordingPlayerNavigation {
  const steps: NavigationStep[] = [];
  const stores = createPlayerStores();
  const port = createTestPlaybackHttp({ pinnedUri: () => undefined });
  const session = createNativeSession({ port, stores, artworkPlaceholderUri: () => '' });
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
        port={port}
        native={createTrackPlayerPlayback(session, testQueue)}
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
