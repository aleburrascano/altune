import type { PropsWithChildren, ReactElement } from 'react';

import {
  PlayerProvider,
  createNativeSession,
  createPlayerStores,
  createTrackPlayerPlayback,
  type PlayerNavigation,
} from '@features/playback';
import { createTestPlaybackHttp } from '@testing/test/api';
import { testAppAuth, testLifecycle, testTelemetry, TestServices } from '@testing/test/services';
import { testPlayerQueue, testQueue } from '@testing/fakes/playback/testQueue';

type NavigationStep = 'player' | 'lyrics' | 'queue' | 'close';

export interface RecordingPlayerNavigation {
  navigation: PlayerNavigation;
  steps: NavigationStep[];
  wrapper: (props: PropsWithChildren) => ReactElement;
}

export function createRecordingPlayerNavigation(): RecordingPlayerNavigation {
  const steps: NavigationStep[] = [];
  const stores = createPlayerStores(testTelemetry);
  const port = createTestPlaybackHttp({ pinnedUri: () => undefined });
  const session = createNativeSession({
    port,
    lifecycle: testLifecycle,
    telemetry: testTelemetry,
    authSource: testAppAuth.source,
    stores,
    artworkPlaceholderUri: () => '',
  });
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
      <TestServices>
        <PlayerProvider
          port={port}
          native={createTrackPlayerPlayback(session, testQueue)}
          navigation={navigation}
          stores={stores}
          queue={testPlayerQueue}
        >
          {children}
        </PlayerProvider>
      </TestServices>
    );
  }
  return { navigation, steps, wrapper };
}
