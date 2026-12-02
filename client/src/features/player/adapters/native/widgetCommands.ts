import { playerQueue } from '@features/player/core/playerRuntime';
import TrackPlayer, { RepeatMode, State } from 'react-native-track-player';

import {
  addWidgetCommandListener,
  drainPendingCommands,
  reloadWidget,
  type WidgetCommandEvent,
} from '@modules/altune-widget';
import { withNativeQueue } from '@features/player/adapters/native/nativeQueueLock';
import { reorderUpcomingNative } from '@features/player/adapters/native/rebuildNativeTail';
import { reportingQueueFailure } from '@features/player/adapters/native/queueFailureReport';
import { primeSignedInUser } from '@shared/auth';
import { trackKey, type TrackKey, type RepeatMode as QueueRepeatMode } from '@shared/catalog';
import { hasSignedInUser } from '@shared/session';

const NATIVE_REPEAT: Record<QueueRepeatMode, RepeatMode> = {
  off: RepeatMode.Off,
  all: RepeatMode.Queue,
  one: RepeatMode.Track,
};

type WidgetAction = () => Promise<void>;

export type WidgetCommandActions = { playPrevious: WidgetAction };

export function startWidgetCommands(actions: WidgetCommandActions): () => void {
  const widgetActions = widgetActionsFor(actions);
  const subscription = addWidgetCommandListener((event) => runWidgetCommand(widgetActions, event));
  drainPendingCommands();
  return () => subscription.remove();
}

function widgetActionsFor(actions: WidgetCommandActions): ReadonlyMap<string, WidgetAction> {
  return new Map([
    ['play-pause', togglePlayPause],
    ['next', skipToNext],
    ['previous', actions.playPrevious],
    ['shuffle', shuffleUpcoming],
    ['repeat', cycleRepeat],
  ]);
}

function runWidgetCommand(
  widgetActions: ReadonlyMap<string, WidgetAction>,
  { command }: WidgetCommandEvent,
): void {
  const action = widgetActions.get(command);
  if (action === undefined) return;
  void reportingQueueFailure(currentQueueTrackKey, `widget:${command}`, () =>
    runSignedInAction(action),
  );
}

async function runSignedInAction(action: WidgetAction): Promise<void> {
  if (!(await isSignedIn())) return;
  await action();
  reloadWidget();
}

async function isSignedIn(): Promise<boolean> {
  if (hasSignedInUser()) return true;
  await primeSignedInUser();
  return hasSignedInUser();
}

function currentQueueTrackKey(): TrackKey | null {
  const current = playerQueue().store.getState().currentTrack();
  return current === null ? null : trackKey(current);
}

async function togglePlayPause(): Promise<void> {
  const { state } = await TrackPlayer.getPlaybackState();
  if (state === State.Playing) await TrackPlayer.pause();
  else await TrackPlayer.play();
}

function skipToNext(): Promise<void> {
  return withNativeQueue(() => TrackPlayer.skipToNext());
}

function shuffleUpcoming(): Promise<void> {
  return reorderUpcomingNative(playerQueue().store.getState().toggleShuffle());
}

async function cycleRepeat(): Promise<void> {
  playerQueue().store.getState().cycleRepeatMode();
  await TrackPlayer.setRepeatMode(NATIVE_REPEAT[playerQueue().store.getState().repeatMode]);
}
