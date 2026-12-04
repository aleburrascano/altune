import 'react-native-gesture-handler/jestSetup';
import { useEffect } from 'react';
import { act, renderRouter, screen } from 'expo-router/testing-library';

import { asTrackId, type PlaybackTrack } from '@shared/catalog';
import { QueueSheet } from '@features/playback';
import { useQueuePlayback } from '@features/playback';
import { makeIdlePlayback } from '@testing/factories';

import RootLayout from '@/app/_layout';

const TRACK: PlaybackTrack = {
  source: { kind: 'library', trackId: asTrackId('wired-1') },
  title: 'Wired Through Mobile',
  artist: 'Wired Artist',
  artworkUrl: null,
};

const TRANSPORT = makeIdlePlayback();

function QueueFedByTheQueueDoorAndReadByThePlayer() {
  const { playFromList } = useQueuePlayback(TRANSPORT);
  useEffect(() => {
    playFromList([TRACK], 0, null);
  }, [playFromList]);
  return <QueueSheet />;
}

describe('the root layout builds one queue store and hands it to the queue and the player', () => {
  it('shows in the player the track that a queue-door caller loaded', async () => {
    renderRouter({ _layout: RootLayout, '(auth)/index': QueueFedByTheQueueDoorAndReadByThePlayer });
    await act(async () => undefined);

    expect(await screen.findByText('Wired Through Mobile')).toBeTruthy();
  }, 60_000);
});
