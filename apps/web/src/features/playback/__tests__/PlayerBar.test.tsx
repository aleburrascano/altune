import {
  actionsOf,
  OPEN_PANEL,
  openNowPlaying,
  PLAYING,
  recording,
  renderPlayback,
} from '@features/playback/__tests__/nowPlayingHarness';
import { trackOf } from '@features/playback/__tests__/playerHarness';
import type { PlayerSnapshot } from '@features/playback/ports/player';
import { expectAccessible } from '@testing/axe';
import { fakePlayer, IDLE_SNAPSHOT } from '@testing/fakePlayer';
import { DRAWER_PX, fakeMedia, WIDE_PX } from '@testing/screenWidth';
import { recordingTelemetry } from '@testing/telemetryFakes';
import { cleanup, fireEvent, screen } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const WITH_QUEUE: PlayerSnapshot = {
  ...PLAYING,
  positionMs: 30_000,
  queue: [trackOf('a'), trackOf('b'), trackOf('c')],
  currentIndex: 0,
};

const PLAY_FAILURE_TEXT = /play this song/i;
const HALF_VOLUME = 0.5;
const UNAVAILABLE_TEXT = /can't be played right now/;
const PLAYING_FROM_TEXT = /Playing from/;

describe('the player bar', () => {
  it('a11y: the bar with the panel open has no axe violations', async () => {
    await openNowPlaying(recording(WITH_QUEUE).player);
    await screen.findByRole('complementary', { name: 'Now playing' });

    await expectAccessible();
  });

  it('a11y: the bar alone has no axe violations', async () => {
    renderPlayback(recording(WITH_QUEUE).player);
    await screen.findByRole('region', { name: 'Player' });

    await expectAccessible();
  });

  it('shows nothing until something is queued', () => {
    renderPlayback(fakePlayer());

    expect(screen.queryByRole('region', { name: 'Player' })).not.toBeInTheDocument();
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('[player-ui.transport.toggle] [player-ui.transport.next] [player-ui.transport.previous] shows the track and pauses, skips with its buttons, recording each', async () => {
    const { player, calls } = recording(WITH_QUEUE);
    const recorded = recordingTelemetry();
    const user = renderPlayback(player, { recorded });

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

  it('offers Play while paused, with the play icon', () => {
    renderPlayback(recording({ ...WITH_QUEUE, phase: 'paused' }).player);

    const play = screen.getByRole('button', { name: 'Play' });
    expect(play.querySelector('rect')).toBeNull();
    expect(play.querySelector('path')).not.toBeNull();
  });

  it('draws a hidden icon in each transport button and the pause icon while playing', () => {
    renderPlayback(recording(WITH_QUEUE).player);

    for (const name of ['Previous', 'Pause', 'Next']) {
      const icon = screen.getByRole('button', { name }).querySelector('svg');
      expect(icon).toHaveAttribute('aria-hidden', 'true');
    }
    expect(screen.getByRole('button', { name: 'Pause' }).querySelector('rect')).not.toBeNull();
  });

  it('[player-ui.shuffle.toggle] [player-ui.repeat.cycle] toggles shuffle and repeat and shows them pressed', async () => {
    const { player, calls } = recording({ ...WITH_QUEUE, shuffled: true, repeat: 'all' });
    const recorded = recordingTelemetry();
    const user = renderPlayback(player, { recorded });

    expect(screen.getByRole('button', { name: 'Shuffle' })).toHaveAttribute('aria-pressed', 'true');
    await user.click(screen.getByRole('button', { name: 'Shuffle' }));
    await user.click(screen.getByRole('button', { name: 'Repeat: all songs' }));

    expect(calls).toEqual(['shuffle', 'repeat']);
    expect(actionsOf(recorded)).toEqual(['player-ui.shuffle.toggle', 'player-ui.repeat.cycle']);
  });

  it('[player-ui.seek.set] seeks and records once when the scrubber is released, not while it moves', () => {
    const { player, calls } = recording(WITH_QUEUE);
    const recorded = recordingTelemetry();
    renderPlayback(player, { recorded });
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

  it('labels the scrubber and shows where the track is', () => {
    renderPlayback(recording(WITH_QUEUE).player);

    expect(screen.getByRole('slider', { name: 'Seek' })).toHaveAttribute(
      'aria-valuetext',
      '0:30 of 3:20',
    );
  });

  it('changes the volume from the bar and records it once on release', () => {
    const { player, calls } = recording(WITH_QUEUE);
    const recorded = recordingTelemetry();
    renderPlayback(player, { recorded });
    const slider = screen.getByRole('slider', { name: 'Volume' });

    fireEvent.change(slider, { target: { value: String(HALF_VOLUME) } });
    fireEvent.blur(slider);

    expect(calls).toEqual([`volume ${String(HALF_VOLUME)}`]);
    expect(actionsOf(recorded)).toEqual(['rate-sleep-volume.volume.set']);
  });

  it('[player-ui.playback.retry] says what went wrong in the bar while the panel is closed, and tries again', async () => {
    const { player, calls } = recording({ ...WITH_QUEUE, phase: 'failed', failure: 'offline' });
    const recorded = recordingTelemetry();
    const user = renderPlayback(player, { recorded });

    expect(screen.getByRole('alert')).toHaveTextContent(PLAY_FAILURE_TEXT);
    await user.click(screen.getByRole('button', { name: 'Try again' }));

    expect(calls).toEqual(['retry']);
    expect(actionsOf(recorded)).toEqual(['player-ui.playback.retry']);
  });

  it('says the queue is playing from your library', async () => {
    await openNowPlaying(recording({ ...WITH_QUEUE, playingFrom: { kind: 'library' } }).player);

    expect(screen.getByText('Playing from your library')).toBeVisible();
  });

  it('says the queue is playing from the playlist the server named', async () => {
    await openNowPlaying(
      recording({
        ...WITH_QUEUE,
        playingFrom: { kind: 'playlist', playlistId: 'p-1', name: 'Road trip' },
      }).player,
    );

    expect(screen.getByText('Playing from Road trip')).toBeVisible();
  });

  it('says nothing about a source when the server sent none', async () => {
    await openNowPlaying(recording(WITH_QUEUE).player);

    expect(screen.queryByText(PLAYING_FROM_TEXT)).not.toBeInTheDocument();
  });

  it('a11y: the notice that the current song cannot play has no axe violations', async () => {
    renderPlayback(recording({ ...WITH_QUEUE, currentUnavailable: true }).player);
    await screen.findByText(UNAVAILABLE_TEXT);

    await expectAccessible();
  });

  it('says the current song cannot play, in the bar and, once open, in the panel only', async () => {
    renderPlayback(recording({ ...WITH_QUEUE, currentUnavailable: true }).player);

    expect(screen.getAllByText(UNAVAILABLE_TEXT)).toHaveLength(1);
    cleanup();
    await openNowPlaying(recording({ ...WITH_QUEUE, currentUnavailable: true }).player);

    expect(screen.getAllByText(UNAVAILABLE_TEXT)).toHaveLength(1);
  });

  it('lets a failure of the song win over the notice that it cannot play', () => {
    renderPlayback(
      recording({
        ...WITH_QUEUE,
        phase: 'failed',
        failure: 'offline',
        currentUnavailable: true,
      }).player,
    );

    expect(screen.getByText(PLAY_FAILURE_TEXT)).toBeVisible();
    expect(screen.queryByText(UNAVAILABLE_TEXT)).not.toBeInTheDocument();
  });

  it('shows the failure once, in the panel, while the panel is open', async () => {
    const user = renderPlayback(
      recording({ ...WITH_QUEUE, phase: 'failed', failure: 'unplayable' }).player,
    );
    await user.click(screen.getByRole('button', OPEN_PANEL));

    expect(screen.getAllByRole('alert')).toHaveLength(1);
    expect(screen.getByRole('alert')).toHaveTextContent("can't be played");
  });
});

describe('the now playing panel', () => {
  it('[player-ui.player.open] [player-ui.player.close] opens from the bar and closes with its own button, giving focus back to the bar', async () => {
    const recorded = recordingTelemetry();
    const user = renderPlayback(recording(WITH_QUEUE).player, { recorded });
    const opener = screen.getByRole('button', OPEN_PANEL);
    expect(opener).toHaveAttribute('aria-expanded', 'false');

    await user.click(opener);
    expect(screen.getByRole('complementary', { name: 'Now playing' })).toBeVisible();
    expect(opener).toHaveAttribute('aria-expanded', 'true');

    await user.click(screen.getByRole('button', { name: 'Close now playing' }));
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
    expect(opener).toHaveFocus();
    expect(actionsOf(recorded)).toEqual(['player-ui.player.open', 'player-ui.player.close']);
  });

  it('closes with Escape from inside the panel', async () => {
    const user = await openNowPlaying(recording(WITH_QUEUE).player);

    await user.click(screen.getByRole('tab', { name: 'Lyrics' }));
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('shows the title and a link from the artist to a search for them', async () => {
    await openNowPlaying(recording(WITH_QUEUE).player);
    const panel = screen.getByRole('complementary', { name: 'Now playing' });

    expect(panel).toHaveTextContent('Title a');
    expect(screen.getByRole('link', { name: 'Ada Artist' })).toHaveAttribute(
      'href',
      '/search?q=Ada+Artist',
    );
  });

  it('[player-ui.queue.open] [player-ui.lyrics.open] switches between Up next and Lyrics', async () => {
    const recorded = recordingTelemetry();
    const user = await openNowPlaying(recording(WITH_QUEUE).player, { recorded });

    expect(screen.getByRole('tab', { name: 'Up next' })).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('list', { name: 'Up next' })).toBeVisible();

    await user.click(screen.getByRole('tab', { name: 'Lyrics' }));
    expect(screen.getByRole('tab', { name: 'Lyrics' })).toHaveAttribute('aria-selected', 'true');
    expect(screen.queryByRole('list', { name: 'Up next' })).not.toBeInTheDocument();
    expect(await screen.findByText('No lyrics for this song.')).toBeVisible();

    await user.click(screen.getByRole('tab', { name: 'Up next' }));
    expect(screen.getByRole('list', { name: 'Up next' })).toBeVisible();
    expect(actionsOf(recorded)).toEqual([
      'player-ui.player.open',
      'player-ui.lyrics.open',
      'player-ui.queue.open',
    ]);
  });

  it('records a screen view for the queue, the lyrics and the options as each shows, and none once closed', async () => {
    const recorded = recordingTelemetry();
    const user = await openNowPlaying(recording(WITH_QUEUE).player, { recorded });

    await user.click(screen.getByRole('tab', { name: 'Lyrics' }));
    await user.click(screen.getByRole('button', { name: 'Player options' }));
    await user.click(screen.getByRole('button', { name: 'Close' }));
    await user.click(screen.getByRole('button', { name: 'Close now playing' }));

    expect(recorded.screenViews).toEqual(['queue', 'player', 'player_options', 'player']);
  });

  it('opens on the lyrics tab from the bar, and the same button closes it again', async () => {
    const user = renderPlayback(recording(WITH_QUEUE).player);

    await user.click(screen.getByRole('button', { name: 'Lyrics' }));
    expect(screen.getByRole('tab', { name: 'Lyrics' })).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('button', { name: 'Lyrics' })).toHaveAttribute('aria-pressed', 'true');

    await user.click(screen.getByRole('button', { name: 'Lyrics' }));
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('[queue.item.play] [queue.item.earlier] [queue.item.later] [queue.item.remove] lists what is up next and lets the person play, move and remove it', async () => {
    const { player, calls } = recording(WITH_QUEUE);
    const recorded = recordingTelemetry();
    const user = await openNowPlaying(player, { recorded });

    expect(screen.getByRole('list', { name: 'Up next' })).toHaveTextContent('Title b');
    expect(screen.getByRole('button', { name: 'Move Title b up' })).toBeDisabled();

    await user.click(screen.getByRole('button', { name: 'Play Title c now' }));
    await user.click(screen.getByRole('button', { name: 'Move Title c up' }));
    await user.click(screen.getByRole('button', { name: 'Move Title b down' }));
    await user.click(screen.getByRole('button', { name: 'Remove Title b from the queue' }));

    expect(calls).toEqual(['jump 2', 'move 2 1', 'move 1 2', 'remove 1']);
    expect(actionsOf(recorded).slice(1)).toEqual([
      'queue.item.play',
      'queue.item.earlier',
      'queue.item.later',
      'queue.item.remove',
    ]);
  });

  it('says so when nothing is queued after the song', async () => {
    await openNowPlaying(recording(PLAYING).player);

    expect(screen.getByText('Nothing is queued after this song.')).toBeVisible();
  });

  it('tells the person the shortcuts are off', async () => {
    await openNowPlaying(recording(WITH_QUEUE).player, { shortcuts: 'off' });

    expect(
      screen.getByText('Keyboard shortcuts are off. Turn them on in Settings.'),
    ).toBeInTheDocument();
  });

  it('lists the shortcuts while they are on', async () => {
    await openNowPlaying(recording(WITH_QUEUE).player);

    expect(screen.getByText('Space or K')).toBeInTheDocument();
  });
});

describe('player options', () => {
  it('[player-ui.options.open] opens from the speed button and closes with Close', async () => {
    const recorded = recordingTelemetry();
    const user = renderPlayback(recording({ ...WITH_QUEUE, rate: 1.5 }).player, { recorded });

    await user.click(screen.getByRole('button', { name: '1.5×, Player options' }));
    expect(screen.getByRole('dialog', { name: 'Player options' })).toBeVisible();

    expect(actionsOf(recorded)).toEqual(['player-ui.options.open']);

    await user.click(screen.getByRole('button', { name: 'Close' }));
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });

  it('names the sleep timer on the speed button while it runs', () => {
    renderPlayback(recording({ ...WITH_QUEUE, sleepMinutesLeft: 15 }).player);

    expect(
      screen.getByRole('button', { name: '1× · 15m, Player options, Pausing in 15 min' }),
    ).toHaveTextContent('1× · 15m');
  });

  it('opens from the panel as well, and closes with Escape', async () => {
    const user = await openNowPlaying(recording(WITH_QUEUE).player);

    await user.click(screen.getByRole('button', { name: 'Player options' }));
    expect(screen.getByRole('dialog', { name: 'Player options' })).toBeVisible();

    await user.keyboard('{Escape}');
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument();
  });
});

describe('keyboard shortcuts', () => {
  it('plays, skips and shuffles from the keyboard', async () => {
    const { player, calls } = recording(WITH_QUEUE);
    const user = renderPlayback(player);

    await user.keyboard('k');
    await user.keyboard('n');
    await user.keyboard('p');
    await user.keyboard('s');

    expect(calls).toEqual(['toggle', 'next', 'previous', 'shuffle']);
  });

  it('leaves the keys alone while the person types', async () => {
    const { player, calls } = recording(WITH_QUEUE);
    const user = renderPlayback(player);

    await user.click(screen.getByRole('textbox', { name: 'Search box' }));
    await user.keyboard('knps ');

    expect(calls).toEqual([]);
  });

  it('does nothing when nothing is queued', async () => {
    const { player, calls } = recording(IDLE_SNAPSHOT);
    const user = renderPlayback(player);

    await user.keyboard('k');

    expect(calls).toEqual([]);
  });

  it('leaves the keys to another dialog that is open on top of the page', async () => {
    const { player, calls } = recording(WITH_QUEUE);
    const user = renderPlayback(player);
    await user.click(screen.getByRole('button', { name: '1×, Player options' }));

    await user.keyboard('kq');

    expect(calls).toEqual([]);
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('does nothing for a letter, a space or an arrow while shortcuts are off', async () => {
    const { player, calls } = recording(WITH_QUEUE);
    const user = renderPlayback(player, { shortcuts: 'off' });

    await user.keyboard('knpsjlrq {ArrowRight}{ArrowLeft}');

    expect(calls).toEqual([]);
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('still plays with the on-screen buttons while shortcuts are off', async () => {
    const { player, calls } = recording(WITH_QUEUE);
    const user = renderPlayback(player, { shortcuts: 'off' });

    await user.click(screen.getByRole('button', { name: 'Pause' }));

    expect(calls).toEqual(['toggle']);
  });

  it('[player-ui.seek.back] [player-ui.seek.forward] records the same action as the button each key mirrors', async () => {
    const recorded = recordingTelemetry();
    const user = renderPlayback(recording(WITH_QUEUE).player, { recorded });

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
    const user = renderPlayback(recording(WITH_QUEUE).player, { shortcuts: 'off', recorded });

    await user.keyboard('kjl');

    expect(actionsOf(recorded)).toEqual([]);
  });

  it('opens the queue with q and records it like the Queue button', async () => {
    const recorded = recordingTelemetry();
    const user = renderPlayback(recording(WITH_QUEUE).player, { recorded });

    await user.keyboard('q');

    expect(screen.getByRole('list', { name: 'Up next' })).toBeVisible();
    expect(actionsOf(recorded)).toEqual(['player-ui.queue.open']);
  });

  it('never closes the panel with q: it opens Up next again, even from the lyrics tab', async () => {
    const user = await openNowPlaying(recording(WITH_QUEUE).player);
    await user.click(screen.getByRole('tab', { name: 'Lyrics' }));

    await user.keyboard('q');
    expect(screen.getByRole('list', { name: 'Up next' })).toBeVisible();
    await user.keyboard('q');

    expect(screen.getByRole('list', { name: 'Up next' })).toBeVisible();
  });
});

describe('what the bar records when it closes the panel', () => {
  it('[player-ui.player.close] records the close, not an open, when the bar button closes the panel', async () => {
    const recorded = recordingTelemetry();
    const user = renderPlayback(recording(WITH_QUEUE).player, { recorded });

    await user.click(screen.getByRole('button', OPEN_PANEL));
    await user.click(screen.getByRole('button', OPEN_PANEL));

    expect(actionsOf(recorded)).toEqual(['player-ui.player.open', 'player-ui.player.close']);
  });

  it('records the close when the Queue and Lyrics buttons close their own tab, and an open when they switch', async () => {
    const recorded = recordingTelemetry();
    const user = renderPlayback(recording(WITH_QUEUE).player, { recorded });

    await user.click(screen.getByRole('button', { name: 'Queue' }));
    await user.click(screen.getByRole('button', { name: 'Lyrics' }));
    await user.click(screen.getByRole('button', { name: 'Lyrics' }));
    await user.click(screen.getByRole('button', { name: 'Queue' }));

    expect(actionsOf(recorded)).toEqual([
      'player-ui.queue.open',
      'player-ui.lyrics.open',
      'player-ui.player.close',
      'player-ui.queue.open',
    ]);
  });
});

describe('the panel by screen width', () => {
  it('starts open above 1180px and closed at 1180px and below', () => {
    renderPlayback(recording(WITH_QUEUE).player, { media: fakeMedia(WIDE_PX) });
    expect(screen.getByRole('complementary', { name: 'Now playing' })).toBeVisible();
    cleanup();

    renderPlayback(recording(WITH_QUEUE).player, { media: fakeMedia(DRAWER_PX) });
    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('closes after a navigation in the drawer widths', async () => {
    const user = renderPlayback(recording(WITH_QUEUE).player, { media: fakeMedia(DRAWER_PX) });
    await user.click(screen.getByRole('button', OPEN_PANEL));
    expect(screen.getByRole('complementary')).toBeVisible();

    await user.click(screen.getByRole('link', { name: 'Elsewhere' }));

    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
  });

  it('stays open after a navigation above 1180px', async () => {
    const user = renderPlayback(recording(WITH_QUEUE).player, { media: fakeMedia(WIDE_PX) });

    await user.click(screen.getByRole('link', { name: 'Elsewhere' }));

    expect(screen.getByRole('complementary')).toBeVisible();
  });

  it('moves focus into the drawer, closes on Escape and gives focus back to its opener', async () => {
    const user = renderPlayback(recording(WITH_QUEUE).player, { media: fakeMedia(DRAWER_PX) });
    const opener = screen.getByRole('button', OPEN_PANEL);

    await user.click(opener);
    expect(screen.getByRole('complementary')).toHaveFocus();
    await user.keyboard('{Escape}');

    expect(screen.queryByRole('complementary')).not.toBeInTheDocument();
    expect(opener).toHaveFocus();
  });

  it('leaves focus where it was while the panel is a column beside the page', async () => {
    const user = renderPlayback(recording(WITH_QUEUE).player, { media: fakeMedia(WIDE_PX) });

    await user.click(screen.getByRole('button', { name: 'Close now playing' }));
    const opener = screen.getByRole('button', OPEN_PANEL);
    await user.click(opener);

    expect(opener).toHaveFocus();
  });

  it('follows the window when it is resized across 1180px', async () => {
    const media = fakeMedia(DRAWER_PX);
    const user = renderPlayback(recording(WITH_QUEUE).player, { media });
    await user.click(screen.getByRole('button', OPEN_PANEL));
    media.setWidth(WIDE_PX);
    await user.click(screen.getByRole('link', { name: 'Elsewhere' }));

    expect(screen.getByRole('complementary')).toBeVisible();
  });
});
