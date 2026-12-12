import { actionsOf } from '@features/playback/__tests__/nowPlayingHarness';
import { trackOf } from '@features/playback/__tests__/playerHarness';
import type { Player, PlayerSnapshot } from '@features/playback/ports/player';
import { PlayerBar } from '@features/playback/view/PlayerBar';
import { PlayerProvider } from '@features/playback/view/PlayerProvider';
import type { ShortcutsPreference } from '@shared/devicePrefs';
import { createDevicePrefs, DevicePrefsProvider } from '@shared/devicePrefs';
import { TelemetryProvider } from '@shared/telemetry';
import { expectAccessible } from '@testing/axe';
import { fakeLyricsPort, fakePlayer, IDLE_SNAPSHOT } from '@testing/fakePlayer';
import type { RecordingTelemetry } from '@testing/telemetryFakes';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { fireEvent, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it } from 'vitest';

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

const PLAY_FAILURE_TEXT = /play this song/i;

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
      seek: (positionMs) => {
        calls.push(`seek ${String(positionMs)}`);
      },
      removeEntry: (index) => {
        calls.push(`remove ${String(index)}`);
      },
      moveEntry: (from, to) => {
        calls.push(`move ${String(from)} ${String(to)}`);
      },
    },
  };
}

function renderBar(
  player: Player,
  shortcuts: ShortcutsPreference = 'on',
  recorded: RecordingTelemetry = recordingTelemetry(),
) {
  const prefs = createDevicePrefs({
    storage: { read: () => shortcuts, write: () => undefined },
    theme: { show: () => undefined },
  });
  render(
    <TelemetryProvider telemetry={recorded.telemetry}>
      <DevicePrefsProvider store={prefs}>
        <PlayerProvider player={player} lyrics={fakeLyricsPort()}>
          <input aria-label="Search box" />
          <PlayerBar />
        </PlayerProvider>
      </DevicePrefsProvider>
    </TelemetryProvider>,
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

  it('[player-ui.transport.toggle] [player-ui.transport.next] [player-ui.transport.previous] shows the track and pauses, skips with its buttons, recording each press', async () => {
    const { player, calls } = recording(PLAYING);
    const recorded = recordingTelemetry();
    const user = renderBar(player, 'on', recorded);

    expect(screen.getByText('Title a')).toBeVisible();
    await user.click(screen.getByRole('button', { name: 'Pause' }));
    await user.click(screen.getByRole('button', { name: 'Next' }));
    await user.click(screen.getByRole('button', { name: 'Previous' }));

    expect(calls).toEqual(['toggle', 'next', 'previous']);
    expect(actionsOf(recorded)).toEqual([
      'player-ui.transport.toggle',
      'player-ui.transport.next',
      'player-ui.transport.previous',
    ]);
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

  it('[player-ui.playback.retry] says what went wrong and lets the person try again', async () => {
    const { player, calls } = recording({ ...PLAYING, phase: 'failed', failure: 'offline' });
    const recorded = recordingTelemetry();
    const user = renderBar(player, 'on', recorded);

    expect(screen.getByRole('alert')).toHaveTextContent(PLAY_FAILURE_TEXT);
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(calls).toEqual(['retry']);
    expect(actionsOf(recorded)).toEqual(['player-ui.playback.retry']);
  });

  it('says a track that cannot be played is unplayable', () => {
    renderBar(recording({ ...PLAYING, phase: 'failed', failure: 'unplayable' }).player);

    expect(screen.getByRole('alert')).toHaveTextContent("can't be played");
  });
});

describe('the now playing view', () => {
  it('[player-ui.player.open] [player-ui.queue.open] [queue.item.earlier] [queue.item.remove] lists what is up next and lets the person move and remove it', async () => {
    const { player, calls } = recording(PLAYING);
    const recorded = recordingTelemetry();
    const user = renderBar(player, 'on', recorded);

    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));
    await user.click(screen.getByRole('button', { name: 'Queue' }));
    const upNext = screen.getByRole('list', { name: 'Up next' });
    expect(upNext).toHaveTextContent('Title b');
    expect(screen.getByRole('button', { name: 'Move Title b up' })).toBeDisabled();

    await user.click(screen.getByRole('button', { name: 'Move Title c up' }));
    await user.click(screen.getByRole('button', { name: 'Remove Title b from the queue' }));

    expect(calls).toEqual(['move 2 1', 'remove 1']);
    expect(actionsOf(recorded)).toEqual([
      'player-ui.player.open',
      'player-ui.queue.open',
      'queue.item.earlier',
      'queue.item.remove',
    ]);
  });

  it('[queue.item.play] [queue.item.later] plays a queued song and moves one later', async () => {
    const { player, calls } = recording(PLAYING);
    const recorded = recordingTelemetry();
    const user = renderBar(
      { ...player, jumpTo: (index) => calls.push(`jump ${String(index)}`) },
      'on',
      recorded,
    );
    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));
    await user.click(screen.getByRole('button', { name: 'Queue' }));

    await user.click(screen.getByRole('button', { name: 'Play Title c now' }));
    await user.click(screen.getByRole('button', { name: 'Move Title b down' }));

    expect(calls).toEqual(['jump 2', 'move 1 2']);
    expect(actionsOf(recorded)).toEqual([
      'player-ui.player.open',
      'player-ui.queue.open',
      'queue.item.play',
      'queue.item.later',
    ]);
  });

  it('[queue.sheet.close] closes the queue sheet back to the player', async () => {
    const recorded = recordingTelemetry();
    const user = renderBar(recording(PLAYING).player, 'on', recorded);
    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));
    await user.click(screen.getByRole('button', { name: 'Queue' }));

    await user.click(screen.getByRole('button', { name: 'Close' }));

    expect(screen.getByRole('dialog', { name: 'Now playing' })).toBeVisible();
    expect(actionsOf(recorded).at(-1)).toBe('queue.sheet.close');
  });

  it('records a screen view for the player, the queue and the options as each opens', async () => {
    const recorded = recordingTelemetry();
    const user = renderBar(recording(PLAYING).player, 'on', recorded);

    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));
    await user.click(screen.getByRole('button', { name: 'Queue' }));
    await user.click(screen.getByRole('button', { name: 'Close' }));
    await user.click(screen.getByRole('button', { name: 'Player options' }));

    expect(recorded.screenViews).toEqual(['player', 'queue', 'player', 'player_options']);
  });

  it('[player-ui.shuffle.toggle] [player-ui.repeat.cycle] toggles shuffle and repeat and shows them pressed', async () => {
    const { player, calls } = recording({ ...PLAYING, shuffled: true, repeat: 'all' });
    const recorded = recordingTelemetry();
    const user = renderBar(player, 'on', recorded);
    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));

    expect(screen.getByRole('button', { name: 'Shuffle' })).toHaveAttribute('aria-pressed', 'true');
    await user.click(screen.getByRole('button', { name: 'Shuffle' }));
    await user.click(screen.getByRole('button', { name: 'Repeat: all songs' }));

    expect(calls).toEqual(['shuffle', 'repeat']);
    expect(actionsOf(recorded)).toEqual([
      'player-ui.player.open',
      'player-ui.shuffle.toggle',
      'player-ui.repeat.cycle',
    ]);
  });

  it('[player-ui.player.close] closes the now playing view with its button', async () => {
    const recorded = recordingTelemetry();
    const user = renderBar(recording(PLAYING).player, 'on', recorded);
    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));

    await user.click(screen.getByRole('button', { name: 'Close' }));

    expect(screen.queryByRole('dialog', { name: 'Now playing' })).not.toBeInTheDocument();
    expect(actionsOf(recorded)).toEqual(['player-ui.player.open', 'player-ui.player.close']);
  });

  it('labels the scrubber and shows where the track is', async () => {
    const user = renderBar(recording(PLAYING).player);
    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));

    expect(screen.getByRole('slider', { name: 'Seek' })).toHaveAttribute(
      'aria-valuetext',
      '0:30 of 3:20',
    );
  });

  it('[player-ui.seek.set] seeks and records once when the scrubber is released, not while it moves', async () => {
    const { player, calls } = recording(PLAYING);
    const recorded = recordingTelemetry();
    const user = renderBar(player, 'on', recorded);
    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));
    const slider = screen.getByRole('slider', { name: 'Seek' });
    const before = actionsOf(recorded).length;

    fireEvent.change(slider, { target: { value: '60000' } });
    fireEvent.change(slider, { target: { value: '90000' } });
    expect(actionsOf(recorded)).toHaveLength(before);
    fireEvent.pointerUp(slider);
    fireEvent.blur(slider);

    expect(calls).toEqual(['seek 90000']);
    expect(actionsOf(recorded).slice(before)).toEqual(['player-ui.seek.set']);
  });

  it('[player-ui.options.open] opens the options from the player', async () => {
    const recorded = recordingTelemetry();
    const user = renderBar(recording(PLAYING).player, 'on', recorded);
    await user.click(screen.getByRole('button', { name: 'Open now playing: Title a' }));

    await user.click(screen.getByRole('button', { name: 'Player options' }));

    expect(screen.getByRole('dialog', { name: 'Player options' })).toBeVisible();
    expect(actionsOf(recorded).at(-1)).toBe('player-ui.options.open');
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

  it('[player-ui.seek.back] [player-ui.seek.forward] records the same action as the button each key mirrors', async () => {
    const recorded = recordingTelemetry();
    const user = renderBar(recording(PLAYING).player, 'on', recorded);

    await user.keyboard('kjlnpsr');

    expect(actionsOf(recorded)).toEqual([
      'player-ui.transport.toggle',
      'player-ui.seek.back',
      'player-ui.seek.forward',
      'player-ui.transport.next',
      'player-ui.transport.previous',
      'player-ui.shuffle.toggle',
      'player-ui.repeat.cycle',
    ]);
  });

  it('records nothing for a key the shortcuts ignore', async () => {
    const recorded = recordingTelemetry();
    const user = renderBar(recording(PLAYING).player, 'off', recorded);

    await user.keyboard('kjl');

    expect(actionsOf(recorded)).toEqual([]);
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

  it('opens the queue with q and records the same action as the Queue button', async () => {
    const recorded = recordingTelemetry();
    const user = renderBar(recording(PLAYING).player, 'on', recorded);

    await user.keyboard('q');

    expect(screen.getByRole('dialog', { name: 'Up next' })).toBeVisible();
    expect(actionsOf(recorded)).toEqual(['player-ui.queue.open']);
  });
});
