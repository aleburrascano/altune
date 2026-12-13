import type { LyricsPort } from '@features/playback';
import { trackOf } from '@features/playback/__tests__/playerHarness';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { NowPlayingPanel } from '@features/playback/view/NowPlayingPanel';
import { PlayerOptionsDialog } from '@features/playback/view/OptionsSheet';
import type { MediaSource } from '@features/playback/view/PanelProvider';
import { PlayerPanelProvider } from '@features/playback/view/PanelProvider';
import { PlayerBar } from '@features/playback/view/PlayerBar';
import { PlayerProvider } from '@features/playback/view/PlayerProvider';
import type { ShortcutsPreference } from '@shared/devicePrefs';
import { createDevicePrefs, DevicePrefsProvider } from '@shared/devicePrefs';
import { TelemetryProvider } from '@shared/telemetry';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fakeLyricsPort, fakePlayer, IDLE_SNAPSHOT } from '@testing/fakePlayer';
import type { RecordingTelemetry } from '@testing/telemetryFakes';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { Link, MemoryRouter } from 'react-router-dom';

export const PLAYING: PlayerSnapshot = {
  ...IDLE_SNAPSHOT,
  current: trackOf('a'),
  phase: 'playing',
  positionMs: 5000,
  durationMs: 200_000,
  queue: [trackOf('a')],
};

const PLAYER_OPTIONS_BUTTON = /Player options/;
const NOW_PLAYING_TITLE_A = /^Now playing: Title a/;

export const OPEN_PANEL = { name: NOW_PLAYING_TITLE_A } as const;

export function recording(snapshot: PlayerSnapshot) {
  const calls: string[] = [];
  function note(name: string): () => void {
    return () => {
      calls.push(name);
    };
  }
  const player: Player = {
    ...fakePlayer(snapshot),
    toggle: note('toggle'),
    skipNext: note('next'),
    skipPrevious: note('previous'),
    toggleShuffle: note('shuffle'),
    cycleRepeat: note('repeat'),
    retry: note('retry'),
    jumpTo: (index) => {
      calls.push(`jump ${String(index)}`);
    },
    removeEntry: (index) => {
      calls.push(`remove ${String(index)}`);
    },
    moveEntry: (from, to) => {
      calls.push(`move ${String(from)} ${String(to)}`);
    },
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
    cancelSleep: note('sleep off'),
  };
  return { player, calls };
}

export function actionsOf(recorded: RecordingTelemetry): unknown[] {
  return recorded.events.map((event) => event.payload?.['action']);
}

interface RenderOptions {
  readonly lyrics?: LyricsPort;
  readonly shortcuts?: ShortcutsPreference;
  readonly recorded?: RecordingTelemetry;
  readonly media?: MediaSource;
}

export function renderPlayback(player: Player, options: RenderOptions = {}) {
  const {
    lyrics = fakeLyricsPort(),
    shortcuts = 'on',
    recorded = recordingTelemetry(),
    media,
  } = options;
  const prefs = createDevicePrefs({
    storage: { read: () => shortcuts, write: () => undefined },
    theme: { show: () => undefined },
  });
  render(
    <QueryClientProvider
      client={new QueryClient({ defaultOptions: { queries: { retry: false } } })}
    >
      <TelemetryProvider telemetry={recorded.telemetry}>
        <DevicePrefsProvider store={prefs}>
          <PlayerProvider player={player} lyrics={lyrics}>
            <MemoryRouter>
              <PlayerPanelProvider media={media}>
                <input aria-label="Search box" />
                <Link to="/elsewhere">Elsewhere</Link>
                <PlayerBar />
                <NowPlayingPanel />
                <PlayerOptionsDialog />
              </PlayerPanelProvider>
            </MemoryRouter>
          </PlayerProvider>
        </DevicePrefsProvider>
      </TelemetryProvider>
    </QueryClientProvider>,
  );
  return userEvent.setup();
}

export async function openNowPlaying(player: Player, options: RenderOptions = {}) {
  const user = renderPlayback(player, options);
  await user.click(screen.getByRole('button', OPEN_PANEL));
  return user;
}

export async function openLyrics(
  player: Player,
  lyrics: LyricsPort,
  recorded: RecordingTelemetry = recordingTelemetry(),
) {
  const user = await openNowPlaying(player, { lyrics, recorded });
  await user.click(screen.getByRole('tab', { name: 'Lyrics' }));
  return user;
}

export async function openOptions(
  player: Player,
  recorded: RecordingTelemetry = recordingTelemetry(),
) {
  const user = renderPlayback(player, { recorded });
  await user.click(screen.getByRole('button', { name: PLAYER_OPTIONS_BUTTON }));
  return user;
}
