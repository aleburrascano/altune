import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { fireEvent, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { DevicePrefsProvider, createDevicePrefs } from '@shared/devicePrefs';
import { PlayerBar } from '@features/playback/view/PlayerBar';
import { PlayerProvider } from '@features/playback/view/PlayerProvider';
import { trackOf } from '@features/playback/__tests__/playerHarness';
import type { Lyrics, LyricsPort } from '@features/playback';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { expectAccessible } from '@testing/axe';
import { IDLE_SNAPSHOT, NO_LYRICS, fakeLyricsPort, fakePlayer } from '@testing/fakePlayer';

const PLAYING: PlayerSnapshot = {
  ...IDLE_SNAPSHOT,
  current: trackOf('a'),
  phase: 'playing',
  positionMs: 5000,
  durationMs: 200_000,
  queue: [trackOf('a')],
};

const SYNCED: Lyrics = {
  plain: 'one\ntwo\nthree',
  syncedLines: [
    { line: 'one', milliseconds: 1000 },
    { line: 'two', milliseconds: 4000 },
    { line: '', milliseconds: 9000 },
  ],
  writers: ['Ada Writer', 'Bo Writer'],
  copyright: '(c) Example Music',
};

const PLAIN: Lyrics = { ...NO_LYRICS, plain: '  la la la\nlo lo  ' };
const LYRIC_LINE_NAME = /^(one|two|Instrumental)$/;
const PLAIN_LYRIC_TEXT = /la la la/;
const FAST = 1.5;
const FIFTEEN = 15;
const QUARTER_VOLUME = 0.25;
const LOUDER = 0.6;

function recording(snapshot: PlayerSnapshot) {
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

async function openNowPlaying(player: Player, lyrics: LyricsPort = fakeLyricsPort()) {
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

async function openLyrics(player: Player, lyrics: LyricsPort) {
  const user = await openNowPlaying(player, lyrics);
  await user.click(screen.getByRole('button', { name: 'Lyrics' }));
  return user;
}

describe('lyrics', () => {
  it('a11y: the synced lyrics have no axe violations', async () => {
    await openLyrics(recording(PLAYING).player, fakeLyricsPort(SYNCED));
    await screen.findByRole('list', { name: 'Lyrics' });

    await expectAccessible();
  });

  it('shows the synced lines, marks the one being sung and the credits', async () => {
    await openLyrics(recording({ ...PLAYING, positionMs: 4500 }).player, fakeLyricsPort(SYNCED));

    const lines = await screen.findAllByRole('button', { name: LYRIC_LINE_NAME });
    expect(lines.map((line) => line.getAttribute('aria-current'))).toEqual([null, 'true', null]);
    expect(within(lines[2] ?? document.body).getByText('♪')).toBeVisible();
    expect(screen.getByText('Written by Ada Writer, Bo Writer')).toBeVisible();
    expect(screen.getByText('(c) Example Music')).toBeVisible();
  });

  it('seeks to a line when it is pressed', async () => {
    const { player, calls } = recording(PLAYING);
    const user = await openLyrics(player, fakeLyricsPort(SYNCED));

    await user.click(await screen.findByRole('button', { name: 'two' }));

    expect(calls).toEqual(['seek 4000']);
  });

  it('shows plain lyrics when there are no synced lines', async () => {
    await openLyrics(recording(PLAYING).player, fakeLyricsPort(PLAIN));

    expect(await screen.findByText(PLAIN_LYRIC_TEXT)).toBeVisible();
    expect(screen.queryByRole('list', { name: 'Lyrics' })).not.toBeInTheDocument();
  });

  it('says so when the track has no lyrics', async () => {
    await openLyrics(recording(PLAYING).player, fakeLyricsPort());

    expect(await screen.findByText('No lyrics for this track.')).toBeVisible();
  });

  it('shows a loading state while the lyrics are on their way', async () => {
    const never: LyricsPort = { get: () => new Promise(() => undefined) };
    await openLyrics(recording(PLAYING).player, never);

    expect(await screen.findByRole('status', { name: 'Loading lyrics' })).toBeVisible();
  });

  it('says it could not load them and tries again on request', async () => {
    let attempts = 0;
    const flaky: LyricsPort = {
      get: () => {
        attempts += 1;
        return attempts === 1 ? Promise.reject(new Error('down')) : Promise.resolve(SYNCED);
      },
    };
    const user = await openLyrics(recording(PLAYING).player, flaky);

    expect(await screen.findByRole('alert')).toHaveTextContent("Couldn't load lyrics.");
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(await screen.findByRole('button', { name: 'one' })).toBeVisible();
  });

  it('asks for the lyrics of the track that is playing', async () => {
    const asked: string[] = [];
    const port: LyricsPort = {
      get: (request) => {
        asked.push(`${request.title} / ${request.artist}`);
        return Promise.resolve(NO_LYRICS);
      },
    };
    await openLyrics(recording(PLAYING).player, port);

    await screen.findByText('No lyrics for this track.');
    expect(asked).toEqual(['Title a / Ada Artist']);
  });

  it('goes back to the player', async () => {
    const user = await openLyrics(recording(PLAYING).player, fakeLyricsPort(SYNCED));

    await user.click(screen.getByRole('button', { name: 'Back to player' }));

    expect(screen.getByRole('dialog', { name: 'Now playing' })).toBeVisible();
  });
});

describe('player options', () => {
  it('a11y: the now-playing view with its options has no axe violations', async () => {
    await openNowPlaying(recording({ ...PLAYING, sleepMinutesLeft: FIFTEEN }).player);

    await expectAccessible();
  });

  it('picks a playback speed', async () => {
    const { player, calls } = recording(PLAYING);
    const user = await openNowPlaying(player);

    expect(screen.getByRole('combobox', { name: 'Playback speed' })).toHaveValue('1');
    await user.selectOptions(screen.getByRole('combobox', { name: 'Playback speed' }), '1.5×');

    expect(calls).toEqual([`rate ${String(FAST)}`]);
  });

  it('shows the speed in use', async () => {
    await openNowPlaying(recording({ ...PLAYING, rate: FAST }).player);

    expect(screen.getByRole('combobox', { name: 'Playback speed' })).toHaveValue(String(FAST));
  });

  it('starts and turns off the sleep timer', async () => {
    const { player, calls } = recording(PLAYING);
    const user = await openNowPlaying(player);

    expect(screen.getByRole('combobox', { name: 'Sleep timer' })).toHaveValue('off');
    await user.selectOptions(screen.getByRole('combobox', { name: 'Sleep timer' }), '15 minutes');

    expect(calls).toEqual(['sleep 15']);
  });

  it('shows the time left and can turn the timer off', async () => {
    const { player, calls } = recording({ ...PLAYING, sleepMinutesLeft: FIFTEEN });
    const user = await openNowPlaying(player);

    expect(screen.getByText('Pausing in 15 min')).toBeVisible();
    await user.selectOptions(screen.getByRole('combobox', { name: 'Sleep timer' }), 'Off');

    expect(calls).toEqual(['sleep off']);
  });

  it('changes the volume and says it as a percentage', async () => {
    const { player, calls } = recording({ ...PLAYING, volume: QUARTER_VOLUME });
    await openNowPlaying(player);
    const slider = screen.getByRole('slider', { name: 'Volume' });

    expect(slider).toHaveAttribute('aria-valuetext', '25%');
    fireEvent.change(slider, { target: { value: String(LOUDER) } });

    expect(calls).toEqual([`volume ${String(LOUDER)}`]);
  });
});
