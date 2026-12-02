import { playbackPort } from '@features/player/core/playerRuntime';
import { asRepeatMode, type SavedQueue } from '@features/player/core/savedQueue';
import { type TrackResponse, canPlay } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/player/core/queueTypes';
import { loadNativeQueue } from '@features/player/adapters/native/loadNativeTrack';
import { reportLoadFailure } from '@features/player/core/playbackErrorStore';
import {
  rebuildOnFirstWorkingRungReportingCurrent,
  showSavedTrackWhileRehydrating,
  type RungOutcome,
} from '@features/player/core/queueResume';
import {
  recordQueueRestoreFailure,
  recordQueueStateRejected,
  type QueueRestoreStage,
} from '@features/player/core/playbackHealth';
import { warnPlayback } from '@features/player/core/errors';
import { warn } from '@shared/log';

function userTookOver(queue: QueueStoreAccess, owned: number): boolean {
  return queue.getState().generation !== owned;
}

function savedTracksMissingFrom(saved: SavedQueue, home: readonly TrackResponse[]): boolean {
  const present = new Set<string>(home.map((t) => t.id));
  return [...saved.naturalOrder, ...saved.trackIds].some((id) => !present.has(id));
}

function warnOnSavedTracksMissingFromLibrary(
  saved: SavedQueue,
  trackMap: ReadonlyMap<string, TrackResponse>,
): void {
  const savedIds = new Set([...saved.naturalOrder, ...saved.trackIds]);
  const missing = [...savedIds].filter((id) => !trackMap.has(id));
  if (!missing.length) return;
  warn('[playback] saved queue tracks missing from the library read; restoring without', {
    missing: missing.length,
    saved: savedIds.size,
  });
}

function rebuildSavedQueue(
  queue: QueueStoreAccess,
  saved: SavedQueue,
  home: readonly TrackResponse[],
): RungOutcome {
  const trackMap = new Map<string, TrackResponse>(home.map((t) => [t.id, t]));
  const isReady = (id: string): boolean => canPlay(trackMap.get(id)?.acquisition_status);
  const source = saved.source;
  warnOnSavedTracksMissingFromLibrary(saved, trackMap);

  return rebuildOnFirstWorkingRungReportingCurrent(queue, saved, trackMap, isReady, source);
}

function applyRepeatMode(queue: QueueStoreAccess, wireRepeatMode: string): void {
  const repeatMode = asRepeatMode(wireRepeatMode);
  if (repeatMode === 'all' || repeatMode === 'one') {
    queue.getState().setRepeatMode(repeatMode);
  }
}

async function resumeNativeQueue(queue: QueueStoreAccess, positionMs: number): Promise<void> {
  const owned = queue.getState().generation;
  const s = queue.getState();
  if (!s.currentTrack() || userTookOver(queue, owned)) return;

  await loadNativeQueue(orderedQueueTracks(s), s.currentIndex, {
    autoplay: false,
    startPositionMs: positionMs,
  });
}

function clearUnbackedPlaceholder(
  queue: QueueStoreAccess,
  placeholderGeneration: number | null,
  stage: QueueRestoreStage,
): void {
  if (placeholderGeneration == null) return;
  if (queue.getState().generation !== placeholderGeneration) return;
  queue.getState().clearQueue();
  warn('[playback] cleared the unbacked resume placeholder', { stage });
}

function reportUnbackedRebuild(
  queue: QueueStoreAccess,
  rebuiltGeneration: number | null,
  err: unknown,
): void {
  const state = queue.getState();
  if (rebuiltGeneration == null || state.generation !== rebuiltGeneration) return;
  const current = state.currentTrack();
  if (current) reportLoadFailure(current, err);
}

type MarkPlaceholder = (generation: number) => void;
type Home = readonly TrackResponse[];

interface RestoreRun {
  queue: QueueStoreAccess;
  stage: QueueRestoreStage;
  owned: number;
  placeholderGeneration: number | null;
  rebuiltGeneration: number | null;
}

function startRun(queue: QueueStoreAccess): RestoreRun {
  const owned = queue.getState().generation;
  return { queue, stage: 'fetch', owned, placeholderGeneration: null, rebuiltGeneration: null };
}

async function readSavedQueue(queue: QueueStoreAccess, owned: number): Promise<SavedQueue | null> {
  const parsed = await playbackPort().getQueueState();
  if (!parsed.ok) {
    warn(`[playback] rejected a malformed saved queue state: ${parsed.error.message}`);
    recordQueueStateRejected();
    return null;
  }
  if (!parsed.value.trackIds.length || userTookOver(queue, owned)) return null;
  return parsed.value;
}

function showPlaceholder(saved: SavedQueue, run: RestoreRun, mark: MarkPlaceholder): void {
  run.stage = 'placeholder';
  const generation = showSavedTrackWhileRehydrating(run.queue, saved);
  run.placeholderGeneration = generation;
  if (generation == null) return;
  run.owned = generation;
  mark(generation);
}

function capLosesSavedTracks(saved: SavedQueue, home: Home, truncated: boolean): boolean {
  if (!truncated || !savedTracksMissingFrom(saved, home)) return false;
  warn('[playback] library read hit its cap and lacks saved tracks; not restoring');
  return true;
}

async function readLibrary(saved: SavedQueue, run: RestoreRun): Promise<Home | null> {
  run.stage = 'tracks';
  const { items, truncated } = await playbackPort().getAllTracks();
  if (!items.length || userTookOver(run.queue, run.owned)) return null;
  return capLosesSavedTracks(saved, items, truncated) ? null : items;
}

function applyRebuilt(queue: QueueStoreAccess, saved: SavedQueue, resumeMs: number): void {
  queue.getState().setResumePosition(resumeMs);
  applyRepeatMode(queue, saved.repeatMode);
}

function rebuildAndApply(saved: SavedQueue, home: Home, run: RestoreRun): number | null {
  run.stage = 'rebuild';
  const rebuilt = rebuildSavedQueue(run.queue, saved, home);
  if (rebuilt.rung === 'exhausted') return null;
  const resumeMs = rebuilt.currentFound ? saved.positionMs : 0;
  applyRebuilt(run.queue, saved, resumeMs);
  run.rebuiltGeneration = run.queue.getState().generation;
  return resumeMs;
}

async function rebuildAndResume(saved: SavedQueue, home: Home, run: RestoreRun): Promise<void> {
  const resumeMs = rebuildAndApply(saved, home, run);
  if (resumeMs == null) return;
  run.stage = 'native';
  await resumeNativeQueue(run.queue, resumeMs);
}

async function runRestore(mark: MarkPlaceholder, run: RestoreRun): Promise<void> {
  const saved = await readSavedQueue(run.queue, run.owned);
  if (!saved) return;
  showPlaceholder(saved, run, mark);
  const home = await readLibrary(saved, run);
  if (home) await rebuildAndResume(saved, home, run);
}

function reportRestoreFailure(run: RestoreRun, err: unknown): void {
  warnPlayback('failed to restore the saved queue', { stage: run.stage }, err);
  recordQueueRestoreFailure(run.stage);
  if (run.stage === 'native') reportUnbackedRebuild(run.queue, run.rebuiltGeneration, err);
}

export async function restoreSavedQueue(
  queue: QueueStoreAccess,
  markPlaceholder: MarkPlaceholder,
): Promise<void> {
  const run = startRun(queue);
  try {
    await runRestore(markPlaceholder, run);
  } catch (err) {
    reportRestoreFailure(run, err);
  } finally {
    clearUnbackedPlaceholder(queue, run.placeholderGeneration, run.stage);
  }
}
