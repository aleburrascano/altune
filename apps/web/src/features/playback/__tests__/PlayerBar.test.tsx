import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';
import { DevicePrefsProvider, createDevicePrefs } from '@shared/devicePrefs';
import type { ShortcutsPreference } from '@shared/devicePrefs';
import { PlayerBar } from '@features/playback/view/PlayerBar';
import { PlayerProvider } from '@features/playback/view/PlayerProvider';
import { trackOf } from '@features/playback/__tests__/playerHarness';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { expectAccessible } from '@testing/axe';
import { IDLE_SNAPSHOT, fakeLyricsPort, fakePlayer } from '@testing/fakePlayer';

const PLAYING: PlayerSnapshot = {
  ...IDLE_SNAPSHOT,
  current: trackOf('a'),
  phase: 'playing',
  positionMs: 30_000,
  durationMs: 200_000,
  queue: [trackOf('a'), trackOf('b'), trackOf('c')],
  currentIndex: 0,
};

interface Recording {
  readonly player: Player;
  readonly calls: string[];
}

const PLAY_FAILURE_TEXT = /play this track/i;

function recording(snapshot: PlayerSnapshot): Recording {
  const calls: string[] = [];
  function note(name: string): () => void {
    return () => {
      calls.push(name);
    };
  }
  return {
    calls,
    player: {
      ...fakePlayer(snapshot),
      toggle: note('toggle'),
      skipNext: note('next'),
      skipPrevious: note('previous'),
      toggleShuffle: note('shuffle'),
      cycleRepeat: note('repeat'),
      retry: note('retry'),
      removeEntry: (index) => {
        calls.push(`remove ${String(index)}`);
      },
      moveEntry: (from, to) => {
        calls.push(`move ${String(from)} ${String(to)}`);
      },
    },
  };
}

function renderBar(player: Player, shortcuts: ShortcutsPreference = 'on') {
  const prefs = createDevicePrefs({
    storage: { read: () => shortcuts, write: () => undefined },
    theme: { show: () => undefined },
  });
  render(
    <DevicePrefsProvider store={prefs}>
      <PlayerProvider player={player} lyrics={fakeLyricsPort()}>
        <input aria-label="Search box" />
        <PlayerBar />
      </PlayerProvider>
    </DevicePrefsProvider>,
  );
  return userEvent.setup();
}

describe('the mini player', () => {
  it('a11y: the player bar with a current track has no axe violations', async () => {
    renderBar(fakePlayer(PLAYING));
    await screen.findByRole('region', { name: 'Player' });

    await expectAccessible();
  });

  it('shows nothing until something is queued', () => {
    renderBar(fakePlayer());

    expect(screen.queryByRole('region', { name: 'Player' })).not.toBeInTheDocument();
  });

  it('shows the track and pauses, skips with its buttons', async () => {
    const { player, calls } = recording(PLAYING);
    const user = renderBar(player);

    expect(screen.getByText('Title a')).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Pause' }));
    await user.click(screen.getByRole('button', { name: 'Next' }));
    await user.click(screen.getByRole('button', { name: 'Previous' }));

    expect(calls).toEqual(['toggle', 'next', 'previous']);
  });

  it('offers Play while paused', () => {
    renderBar(recording({ ...PLAYING, phase: 'paused' }).player);

    expect(screen.getByRole('button', { name: 'Play' })).toBeVisible();
  });

  it('draws an icon beside each transport label, pause while playing and play while paused', () => {
    renderBar(recording(PLAYING).player);

    for (const name of ['Previous', 'Pause', 'Next']) {
      const icon = screen.getByRole('button', { name }).querySelector('svg');
      expect(icon).toHaveAttribute('aria-hidden', 'true');
    }
    expect(screen.getByRole('button', { name: 'Pause' }).querySelector('rect')).not.toBeNull();
  });

  it('draws the play icon while paused', () => {
    renderBar(recording({ ...PLAYING, phase: 'paused' }).player);

    const play = screen.getByRole('button', { name: 'Play' });
    expect(play.querySelector('rect')).toBeNull();
    expect(play.querySelector('path')).not.toBeNull();
  });

  it('says what went wrong and lets the person try again', async () => {
    const { player, calls } = recording({ ...PLAYING, phase: 'failed', failure: 'offline' });
    const user = renderBar(player);

    expect(screen.getByRole('alert')).toHaveTextContent(PLAY_FAILURE_TEXT);
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(calls).toEqual(['retry']);
  });

  it('says a track that cannot be played is unplayable', () => {
    renderBar(recording({ ...PLAYING, phase: 'failed', failure: 'unplayable' }).player);

    expect(screen.getByRole('alert')).toHaveTextContent("can't be played");
  });
});

describe('the now playing view', () => {
  it('lists what is up next and lets the person move and remove it', async () => {
    const { player, calls } = recording(PLAYING);
    const user = renderBar(player);

    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));
    const upNext = screen.getByRole('list', { name: 'Up next' });
    expect(upNext).toHaveTextContent('Title b');
    expect(screen.getByRole('button', { name: 'Move Title b up' })).toBeDisabled();

    await user.click(screen.getByRole('button', { name: 'Move Title c up' }));
    await user.click(screen.getByRole('button', { name: 'Remove Title b from the queue' }));

    expect(calls).toEqual(['move 2 1', 'remove 1']);
  });

  it('toggles shuffle and repeat and shows them pressed', async () => {
    const { player, calls } = recording({ ...PLAYING, shuffled: true, repeat: 'all' });
    const user = renderBar(player);
    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));

    expect(screen.getByRole('button', { name: 'Shuffle' })).toHaveAttribute('aria-pressed', 'true');
    await user.click(screen.getByRole('button', { name: 'Shuffle' }));
    await user.click(screen.getByRole('button', { name: 'Repeat: all tracks' }));

    expect(calls).toEqual(['shuffle', 'repeat']);
  });

  it('labels the scrubber and shows where the track is', async () => {
    const user = renderBar(recording(PLAYING).player);
    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));

    expect(screen.getByRole('slider', { name: 'Seek' })).toHaveAttribute(
      'aria-valuetext',
      '0:30 of 3:20',
    );
  });
});

describe('keyboard shortcuts', () => {
  it('plays, skips and shuffles from the keyboard', async () => {
    const { player, calls } = recording(PLAYING);
    const user = renderBar(player);

    await user.keyboard('k');
    await user.keyboard('n');
    await user.keyboard('p');
    await user.keyboard('s');

    expect(calls).toEqual(['toggle', 'next', 'previous', 'shuffle']);
  });

  it('leaves the keys alone while the person types', async () => {
    const { player, calls } = recording(PLAYING);
    const user = renderBar(player);

    await user.click(screen.getByRole('textbox', { name: 'Search box' }));
    await user.keyboard('knps ');

    expect(calls).toEqual([]);
  });

  it('does nothing when nothing is queued', async () => {
    const { player, calls } = recording(IDLE_SNAPSHOT);
    const user = renderBar(player);

    await user.keyboard('k');

    expect(calls).toEqual([]);
  });

  it('leaves the keys to another dialog that is open on top of the page', async () => {
    const { player, calls } = recording(PLAYING);
    const user = renderBar(player);
    render(
      <div role="dialog" aria-label="Add to playlist">
        <button type="button">Choose</button>
      </div>,
    );

    await user.click(screen.getByRole('button', { name: 'Choose' }));
    await user.keyboard('kq');

    expect(calls).toEqual([]);
    expect(screen.queryByRole('dialog', { name: 'Now playing' })).not.toBeInTheDocument();
  });

  it('does nothing for a letter, a space or an arrow while shortcuts are off', async () => {
    const { player, calls } = recording(PLAYING);
    const user = renderBar(player, 'off');

    await user.keyboard('knpsjlrq {ArrowRight}{ArrowLeft}');

    expect(calls).toEqual([]);
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('still plays with the on-screen buttons while shortcuts are off', async () => {
    const { player, calls } = recording(PLAYING);
    const user = renderBar(player, 'off');

    await user.click(screen.getByRole('button', { name: 'Pause' }));

    expect(calls).toEqual(['toggle']);
  });

  it('tells the person the shortcuts are off, in the now-playing view', async () => {
    const user = renderBar(recording(PLAYING).player, 'off');

    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));

    expect(
      screen.getByText('Keyboard shortcuts are off. Turn them on in Settings.'),
    ).toBeInTheDocument();
  });

  it('opens the queue with q', async () => {
    const user = renderBar(recording(PLAYING).player);

    await user.keyboard('q');

    expect(screen.getByRole('dialog')).toBeVisible();
  });
});
