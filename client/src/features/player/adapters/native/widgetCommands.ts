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
import { trackKey, type TrackKey } from '@shared/catalog';
import type {
  QueueStoreAccess,
  RepeatMode as QueueRepeatMode,
} from '@features/player/core/queueTypes';
import { hasSignedInUser } from '@shared/session';

const NATIVE_REPEAT: Record<QueueRepeatMode, RepeatMode> = {
  off: RepeatMode.Off,
  all: RepeatMode.Queue,
  one: RepeatMode.Track,
};

type WidgetAction = () => Promise<void>;

export type WidgetCommandActions = { playPrevious: WidgetAction };

export function startWidgetCommands(
  queue: QueueStoreAccess,
  actions: WidgetCommandActions,
): () => void {
  const widgetActions = widgetActionsFor(queue, actions);
  const subscription = addWidgetCommandListener((event) =>
    runWidgetCommand(queue, widgetActions, event),
  );
  drainPendingCommands();
  return () => subscription.remove();
}

function widgetActionsFor(
  queue: QueueStoreAccess,
  actions: WidgetCommandActions,
): ReadonlyMap<string, WidgetAction> {
  return new Map([
    ['play-pause', togglePlayPause],
    ['next', skipToNext],
    ['previous', actions.playPrevious],
    ['shuffle', () => shuffleUpcoming(queue)],
    ['repeat', () => cycleRepeat(queue)],
  ]);
}

function runWidgetCommand(
  queue: QueueStoreAccess,
  widgetActions: ReadonlyMap<string, WidgetAction>,
  { command }: WidgetCommandEvent,
): void {
  const action = widgetActions.get(command);
  if (action === undefined) return;
  void reportingQueueFailure(
    () => currentQueueTrackKey(queue),
    `widget:${command}`,
    () => runSignedInAction(action),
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

function currentQueueTrackKey(queue: QueueStoreAccess): TrackKey | null {
  const current = queue.getState().currentTrack();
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

function shuffleUpcoming(queue: QueueStoreAccess): Promise<void> {
  return reorderUpcomingNative(queue, queue.getState().toggleShuffle());
}

async function cycleRepeat(queue: QueueStoreAccess): Promise<void> {
  queue.getState().cycleRepeatMode();
  await TrackPlayer.setRepeatMode(NATIVE_REPEAT[queue.getState().repeatMode]);
}
