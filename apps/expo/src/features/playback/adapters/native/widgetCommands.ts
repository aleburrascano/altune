import TrackPlayer, { RepeatMode, State } from 'react-native-track-player';

import {
  addWidgetCommandListener,
  drainPendingCommands,
  reloadWidget,
  type WidgetCommandEvent,
} from '@modules/altune-widget';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { reorderUpcomingNative } from '@features/playback/adapters/native/rebuildNativeTail';
import { reportingQueueFailure } from '@features/playback/adapters/native/queue/failureReport';
import { primeSignedInUser } from '@shared/auth';
import { trackKey, type TrackKey } from '@shared/catalog';
import type {
  QueueStoreAccess,
  RepeatMode as QueueRepeatMode,
} from '@features/playback/core/queueTypes';

const NATIVE_REPEAT: Record<QueueRepeatMode, RepeatMode> = {
  off: RepeatMode.Off,
  all: RepeatMode.Queue,
  one: RepeatMode.Track,
};

type WidgetAction = () => Promise<void>;

export interface WidgetCommandActions {
  playPrevious: WidgetAction;
}

export function startWidgetCommands(
  session: NativeSession,
  queue: QueueStoreAccess,
  actions: WidgetCommandActions,
): () => void {
  const widgetActions = widgetActionsFor(session, queue, actions);
  const subscription = addWidgetCommandListener((event) =>
    runWidgetCommand(session, queue, widgetActions, event),
  );
  drainPendingCommands();
  return () => subscription.remove();
}

function widgetActionsFor(
  session: NativeSession,
  queue: QueueStoreAccess,
  actions: WidgetCommandActions,
): ReadonlyMap<string, WidgetAction> {
  return new Map([
    ['play-pause', togglePlayPause],
    ['next', () => skipToNext(session)],
    ['previous', actions.playPrevious],
    ['shuffle', () => shuffleUpcoming(session, queue)],
    ['repeat', () => cycleRepeat(queue)],
  ]);
}

function runWidgetCommand(
  session: NativeSession,
  queue: QueueStoreAccess,
  widgetActions: ReadonlyMap<string, WidgetAction>,
  { command }: WidgetCommandEvent,
): void {
  const { stores } = session;
  const action = widgetActions.get(command);
  if (action === undefined) return;
  void reportingQueueFailure(
    stores,
    () => currentQueueTrackKey(queue),
    `widget:${command}`,
    () => runSignedInAction(session, action),
  );
}

async function runSignedInAction(session: NativeSession, action: WidgetAction): Promise<void> {
  if (!(await isSignedIn(session))) return;
  await action();
  reloadWidget();
}

async function isSignedIn({ lifecycle, authSource }: NativeSession): Promise<boolean> {
  if (lifecycle.hasSignedInUser()) return true;
  await primeSignedInUser(authSource, lifecycle);
  return lifecycle.hasSignedInUser();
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

function skipToNext(session: NativeSession): Promise<void> {
  const { queueLock } = session;
  return queueLock.run(() => TrackPlayer.skipToNext());
}

function shuffleUpcoming(session: NativeSession, queue: QueueStoreAccess): Promise<void> {
  return reorderUpcomingNative(session, queue, queue.getState().toggleShuffle());
}

async function cycleRepeat(queue: QueueStoreAccess): Promise<void> {
  queue.getState().cycleRepeatMode();
  await TrackPlayer.setRepeatMode(NATIVE_REPEAT[queue.getState().repeatMode]);
}
