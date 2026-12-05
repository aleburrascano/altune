import { testQueue } from '@testing/fakes/playback/testQueue';
import { TestQueueProvider } from '@testing/fakes/playback/TestQueueProvider';
import React from 'react';
import { fireEvent, render, screen } from '@testing-library/react-native';
import { asTrackId } from '@shared/catalog';
import { PlaybackContext } from '@features/playback/view/usePlayback';
import type { PlaybackContextValue } from '@features/playback/ports/ports';
import { makeIdlePlayback } from '@testing/factories';

import { PlayerBar } from '@features/playback/view/PlayerBar';
import { libraryTrack } from '@features/playback/__tests__/fixtures';
import { createRecordingPlayerNavigation } from '@testing/fakes/playback/recordingPlayerNavigation';

const navigation = createRecordingPlayerNavigation();
const RESTART_THRESHOLD_MS = 3_000;
const PLAYBACK_POSITION_LABEL = /^Playback position/;
const REPEAT_LABEL = /^Repeat/;
const SEEK_FORWARD_TARGET_MS = 45000;

const TRACK = libraryTrack();
const NEXT_TRACK = libraryTrack({ source: { kind: 'library', trackId: asTrackId('trk-2') } });

function idleFixture(): PlaybackContextValue {
  return makeIdlePlayback();
}

function renderBar(value: Partial<PlaybackContextValue>) {
  const merged = { ...idleFixture(), ...value };
  render(
    <TestQueueProvider>
      <PlaybackContext.Provider value={merged}>
        <PlayerBar />
      </PlaybackContext.Provider>
    </TestQueueProvider>,
    { wrapper: navigation.wrapper },
  );
  return merged;
}

beforeEach(() => {
  testQueue.getState().setRepeatMode('off');
  navigation.steps.length = 0;
  testQueue.getState().loadQueue([TRACK, NEXT_TRACK], 0, null);
});

afterEach(() => {
  testQueue.getState().clearQueue();
});

describe('PlayerBar — idle state', () => {
  it('shows a placeholder instead of disappearing when nothing is playing', () => {
    renderBar({});

    expect(screen.getByText('Pick something to play')).toBeTruthy();
  });
});

describe('PlayerBar — playing controls', () => {
  it('pauses a playing track', () => {
    const controls = renderBar({ status: 'playing', track: TRACK });

    fireEvent.press(screen.getByLabelText('Pause'));

    expect(controls.pause).toHaveBeenCalledTimes(1);
  });

  it('resumes a paused track', () => {
    const controls = renderBar({ status: 'paused', track: TRACK });

    fireEvent.press(screen.getByLabelText('Play'));

    expect(controls.resume).toHaveBeenCalledTimes(1);
  });

  it('skips to the next track', () => {
    const controls = renderBar({ status: 'playing', track: TRACK });

    fireEvent.press(screen.getByLabelText('Next track'));

    expect(controls.skipNext).toHaveBeenCalledTimes(1);
  });

  it('seeks through the scrubber', () => {
    const controls = renderBar({
      status: 'playing',
      track: TRACK,
      positionMs: 30000,
      durationMs: 200000,
    });

    fireEvent(screen.getByLabelText(PLAYBACK_POSITION_LABEL), 'accessibilityAction', {
      nativeEvent: { actionName: 'increment' },
    });

    expect(controls.seekTo).toHaveBeenCalledWith(SEEK_FORWARD_TARGET_MS);
  });
});

describe('PlayerBar — the action offered for a failed track', () => {
  it('offers a retry for a network failure, which may succeed on a second try', () => {
    const controls = renderBar({
      status: 'error',
      track: TRACK,
      errorMessage: 'Could not load this track',
      errorKind: 'network',
    });

    fireEvent.press(screen.getByLabelText('Retry'));

    expect(screen.queryByLabelText('Skip track')).toBeNull();
    expect(controls.retry).toHaveBeenCalledTimes(1);
  });

  it('offers a skip instead of a retry for a track that is permanently gone', () => {
    const controls = renderBar({
      status: 'error',
      track: TRACK,
      errorMessage: 'Could not load this track',
      errorKind: 'not_found',
    });

    fireEvent.press(screen.getByLabelText('Skip track'));

    expect(screen.queryByLabelText('Retry')).toBeNull();
    expect(controls.skipNext).toHaveBeenCalledTimes(1);
  });
});

describe('PlayerBar — queue and lyrics', () => {
  it('opens the queue page', () => {
    renderBar({ status: 'playing', track: TRACK });

    fireEvent.press(screen.getByLabelText('View queue'));

    expect(navigation.steps).toEqual(['queue']);
  });

  it('opens the lyrics page', () => {
    renderBar({ status: 'playing', track: TRACK });

    fireEvent.press(screen.getByLabelText('View lyrics'));

    expect(navigation.steps).toEqual(['lyrics']);
  });
});

describe('PlayerBar — previous, shuffle and repeat, as on the full player', () => {
  it('restarts the current track when Previous is pressed 30 seconds in', () => {
    testQueue.getState().loadQueue([NEXT_TRACK, TRACK], 1, null);
    const controls = renderBar({
      status: 'playing',
      track: TRACK,
      positionMs: 30000,
      durationMs: 200000,
    });

    fireEvent.press(screen.getByLabelText('Previous track'));

    expect(controls.seekTo).toHaveBeenCalledWith(0);
    expect(controls.skipPrevious).not.toHaveBeenCalled();
  });

  it('goes back a track when Previous is pressed in the first second', () => {
    testQueue.getState().loadQueue([NEXT_TRACK, TRACK], 1, null);
    const controls = renderBar({
      status: 'playing',
      track: TRACK,
      positionMs: 1000,
      durationMs: 200000,
    });

    fireEvent.press(screen.getByLabelText('Previous track'));

    expect(controls.skipPrevious).toHaveBeenCalledTimes(1);
    expect(controls.seekTo).not.toHaveBeenCalled();
  });

  it('restarts the track when Previous is pressed a millisecond past the restart threshold', () => {
    testQueue.getState().loadQueue([NEXT_TRACK, TRACK], 1, null);
    const controls = renderBar({
      status: 'playing',
      track: TRACK,
      positionMs: RESTART_THRESHOLD_MS + 1,
      durationMs: 200000,
    });

    fireEvent.press(screen.getByLabelText('Previous track'));

    expect(controls.seekTo).toHaveBeenCalledWith(0);
    expect(controls.skipPrevious).not.toHaveBeenCalled();
  });

  it('goes back a track when Previous is pressed exactly at the restart threshold', () => {
    testQueue.getState().loadQueue([NEXT_TRACK, TRACK], 1, null);
    const controls = renderBar({
      status: 'playing',
      track: TRACK,
      positionMs: RESTART_THRESHOLD_MS,
      durationMs: 200000,
    });

    fireEvent.press(screen.getByLabelText('Previous track'));

    expect(controls.skipPrevious).toHaveBeenCalledTimes(1);
    expect(controls.seekTo).not.toHaveBeenCalled();
  });

  it('disables Next on the last track of the queue', () => {
    testQueue.getState().loadQueue([TRACK], 0, null);
    const controls = renderBar({ status: 'playing', track: TRACK });

    const next = screen.getByLabelText('Next track');
    fireEvent.press(next);

    expect(next.props.accessibilityState).toEqual({ disabled: true });
    expect(controls.skipNext).not.toHaveBeenCalled();
  });

  it('shuffles the queue when shuffle is pressed', () => {
    renderBar({ status: 'playing', track: TRACK });

    fireEvent.press(screen.getByLabelText('Enable shuffle'));

    expect(testQueue.getState().shuffled).toBe(true);
    expect(screen.getByLabelText('Disable shuffle')).toBeTruthy();
  });

  it('cycles repeat from off to all to one', () => {
    renderBar({ status: 'playing', track: TRACK });

    fireEvent.press(screen.getByLabelText('Repeat: off'));
    expect(testQueue.getState().repeatMode).toBe('all');

    fireEvent.press(screen.getByLabelText(REPEAT_LABEL));
    expect(testQueue.getState().repeatMode).toBe('one');
    expect(screen.getByLabelText('Repeat: one')).toBeTruthy();
  });
});

describe('PlayerBar — a track still loading or of unknown length', () => {
  it('shows the loading track instead of the idle placeholder, with no error action', () => {
    renderBar({ status: 'loading', track: TRACK });

    expect(screen.getByText('A Title')).toBeTruthy();
    expect(screen.getByText('An Artist')).toBeTruthy();
    expect(screen.queryByText('Pick something to play')).toBeNull();
    expect(screen.queryByLabelText('Retry')).toBeNull();
    expect(screen.queryByLabelText('Skip track')).toBeNull();
  });

  it('does not seek while the track has no duration yet', () => {
    const controls = renderBar({
      status: 'playing',
      track: TRACK,
      positionMs: 5000,
      durationMs: 0,
    });

    const scrubber = screen.getByLabelText(PLAYBACK_POSITION_LABEL);
    fireEvent(scrubber, 'accessibilityAction', { nativeEvent: { actionName: 'increment' } });
    fireEvent(scrubber, 'accessibilityAction', { nativeEvent: { actionName: 'decrement' } });

    expect(controls.seekTo).not.toHaveBeenCalled();
  });
});

describe('PlayerBar — a permanently gone track at the end of the queue', () => {
  it('offers neither a retry nor a skip when there is nothing to skip to', () => {
    testQueue.getState().loadQueue([TRACK], 0, null);
    renderBar({
      status: 'error',
      track: TRACK,
      errorMessage: 'Could not load this track',
      errorKind: 'not_found',
    });

    expect(screen.queryByLabelText('Retry')).toBeNull();
    expect(screen.queryByLabelText('Skip track')).toBeNull();
  });
});

describe('PlayerBar — opening the full player', () => {
  it('pushes the player page when the artwork and title are pressed', () => {
    renderBar({ status: 'playing', track: TRACK });

    fireEvent.press(screen.getByLabelText(`Open player: ${TRACK.title} by ${TRACK.artist}`));

    expect(navigation.steps).toEqual(['player']);
  });
});
