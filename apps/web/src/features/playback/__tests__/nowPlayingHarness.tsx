import type { LyricsPort } from '@features/playback';
import { trackOf } from '@features/playback/__tests__/playerHarness';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { PlayerBar } from '@features/playback/view/PlayerBar';
import { PlayerProvider } from '@features/playback/view/PlayerProvider';
import { createDevicePrefs, DevicePrefsProvider } from '@shared/devicePrefs';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fakeLyricsPort, fakePlayer, IDLE_SNAPSHOT } from '@testing/fakePlayer';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';

export const PLAYING: PlayerSnapshot = {
  ...IDLE_SNAPSHOT,
  current: trackOf('a'),
  phase: 'playing',
  positionMs: 5000,
  durationMs: 200_000,
  queue: [trackOf('a')],
};

export function recording(snapshot: PlayerSnapshot) {
  const calls: string[] = [];
  const player: Player = {
    ...fakePlayer(snapshot),
    seek: (ms) => {
      calls.push(`seek ${String(ms)}`);
    },
    setRate: (rate) => {
      calls.push(`rate ${String(rate)}`);
    },
    setVolume: (volume) => {
      calls.push(`volume ${String(volume)}`);
    },
    startSleep: (minutes) => {
      calls.push(`sleep ${String(minutes)}`);
    },
    cancelSleep: () => {
      calls.push('sleep off');
    },
  };
  return { player, calls };
}

export async function openNowPlaying(player: Player, lyrics: LyricsPort = fakeLyricsPort()) {
  const prefs = createDevicePrefs({
    storage: { read: () => 'on', write: () => undefined },
    theme: { show: () => undefined },
  });
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <DevicePrefsProvider store={prefs}>
        <PlayerProvider player={player} lyrics={lyrics}>
          <PlayerBar />
        </PlayerProvider>
      </DevicePrefsProvider>
    </QueryClientProvider>,
  );
  const user = userEvent.setup();
  await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));
  return user;
}

export async function openLyrics(player: Player, lyrics: LyricsPort) {
  const user = await openNowPlaying(player, lyrics);
  await user.click(screen.getByRole('button', { name: 'Lyrics' }));
  return user;
}
