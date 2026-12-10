import {
  asRepeatMode,
  type LibraryTrack,
  type SavedQueue,
} from '@features/playback/core/savedQueue';
import { canPlay } from '@shared/catalog';
import { orderedQueueTracks, type QueueStoreAccess } from '@features/playback/core/queueTypes';
import { loadNativeQueue } from '@features/playback/adapters/native/loadNativeTrack';
import type { NativeSession } from '@features/playback/adapters/native/nativeSession';
import { reportLoadFailure } from '@features/playback/core/playbackErrorStore';
import {
  NO_STEPS,
  planFirstWorkingRungReportingCurrent,
  planSavedTrackWhileRehydrating,
  type QueuePlan,
  type RungOutcome,
} from '@features/playback/core/queue/resume';
import { applyQueuePlan, queueGeneration } from '@features/playback/adapters/native/queue/plan';
import {
  recordQueueRestoreFailure,
  recordQueueStateRejected,
  type QueueRestoreStage,
} from '@features/playback/core/playbackHealth';
import { warnPlayback } from '@features/playback/core/errors';
import { warn } from '@shared/log';

function userTookOver(queue: QueueStoreAccess, owned: number): boolean {
  return queueGeneration(queue) !== owned;
}

function savedTracksMissingFrom(saved: SavedQueue, home: readonly LibraryTrack[]): boolean {
  const present = new Set<string>(home.map((t) => t.id));
  return [...saved.naturalOrder, ...saved.trackIds].some((id) => !present.has(id));
}

function warnOnSavedTracksMissingFromLibrary(
  saved: SavedQueue,
  trackMap: ReadonlyMap<string, LibraryTrack>,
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
  session: NativeSession,
  saved: SavedQueue,
  home: readonly LibraryTrack[],
): RungOutcome {
  const { stores } = session;
  const trackMap = new Map<string, LibraryTrack>(home.map((t) => [t.id, t]));
  function isReady(id: string): boolean {
    return canPlay(trackMap.get(id)?.acquisitionStatus);
  }
  const source = saved.source;
  warnOnSavedTracksMissingFromLibrary(saved, trackMap);

  return planFirstWorkingRungReportingCurrent(stores.health, saved, trackMap, isReady, source);
}

function repeatModePlan(wireRepeatMode: string): QueuePlan {
  const mode = asRepeatMode(wireRepeatMode);
  return mode === 'all' || mode === 'one' ? [{ kind: 'repeatMode', mode }] : NO_STEPS;
}

async function resumeNativeQueue(
  session: NativeSession,
  queue: QueueStoreAccess,
  positionMs: number,
): Promise<void> {
  const s = queue.getState();
  if (!s.currentTrack()) return;

  await loadNativeQueue(session, orderedQueueTracks(s), s.currentIndex, {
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
  if (queueGeneration(queue) !== placeholderGeneration) return;
  applyQueuePlan(queue, [{ kind: 'clear' }]);
  warn('[playback] cleared the unbacked resume placeholder', { stage });
}

function reportUnbackedRebuild(
  session: NativeSession,
  queue: QueueStoreAccess,
  rebuiltGeneration: number | null,
  err: unknown,
): void {
  const { stores } = session;
  if (rebuiltGeneration == null || queueGeneration(queue) !== rebuiltGeneration) return;
  const current = queue.getState().currentTrack();
  if (current) reportLoadFailure(stores, current, err);
}

type MarkPlaceholder = (generation: number) => void;
type Home = readonly LibraryTrack[];

interface RestoreRun {
  queue: QueueStoreAccess;
  stage: QueueRestoreStage;
  owned: number;
  placeholderGeneration: number | null;
  rebuiltGeneration: number | null;
}

function startRun(queue: QueueStoreAccess): RestoreRun {
  const owned = queueGeneration(queue);
  return { queue, stage: 'fetch', owned, placeholderGeneration: null, rebuiltGeneration: null };
}

async function readSavedQueue(
  session: NativeSession,
  queue: QueueStoreAccess,
  owned: number,
): Promise<SavedQueue | null> {
  const { port, stores } = session;
  const parsed = await port.getQueueState();
  if (!parsed.ok) {
    warn(`[playback] rejected a malformed saved queue state: ${parsed.error.message}`);
    recordQueueStateRejected(stores.health);
    return null;
  }
  if (!parsed.value.trackIds.length || userTookOver(queue, owned)) return null;
  return parsed.value;
}

function showPlaceholder(saved: SavedQueue, run: RestoreRun, mark: MarkPlaceholder): void {
  run.stage = 'placeholder';
  const plan = planSavedTrackWhileRehydrating(saved);
  if (plan === null) {
    run.placeholderGeneration = null;
    return;
  }
  applyQueuePlan(run.queue, plan);
  const generation = queueGeneration(run.queue);
  run.placeholderGeneration = generation;
  run.owned = generation;
  mark(generation);
}

function capLosesSavedTracks(saved: SavedQueue, home: Home): boolean {
  if (!savedTracksMissingFrom(saved, home)) return false;
  warn('[playback] library read hit its cap and lacks saved tracks; not restoring');
  return true;
}

async function readLibrary(
  session: NativeSession,
  saved: SavedQueue,
  run: RestoreRun,
): Promise<Home | null> {
  const { port } = session;
  run.stage = 'tracks';
  const { items, truncated } = await port.getAllTracks();
  if (!items.length || userTookOver(run.queue, run.owned)) return null;
  return truncated && capLosesSavedTracks(saved, items) ? null : items;
}

function rebuildAndApply(
  session: NativeSession,
  saved: SavedQueue,
  home: Home,
  run: RestoreRun,
): number | null {
  run.stage = 'rebuild';
  const rebuilt = rebuildSavedQueue(session, saved, home);
  if (rebuilt.rung === 'exhausted') return null;
  const resumeMs = rebuilt.currentFound ? saved.positionMs : 0;
  applyQueuePlan(run.queue, [
    ...rebuilt.plan,
    { kind: 'resumePosition', positionMs: resumeMs },
    ...repeatModePlan(saved.repeatMode),
  ]);
  run.rebuiltGeneration = queueGeneration(run.queue);
  return resumeMs;
}

async function rebuildAndResume(
  session: NativeSession,
  saved: SavedQueue,
  home: Home,
  run: RestoreRun,
): Promise<void> {
  const resumeMs = rebuildAndApply(session, saved, home, run);
  if (resumeMs == null) return;
  run.stage = 'native';
  await resumeNativeQueue(session, run.queue, resumeMs);
}

async function runRestore(
  session: NativeSession,
  mark: MarkPlaceholder,
  run: RestoreRun,
): Promise<void> {
  const saved = await readSavedQueue(session, run.queue, run.owned);
  if (!saved) return;
  showPlaceholder(saved, run, mark);
  const home = await readLibrary(session, saved, run);
  if (home) await rebuildAndResume(session, saved, home, run);
}

function reportRestoreFailure(session: NativeSession, run: RestoreRun, err: unknown): void {
  const { stores } = session;
  warnPlayback('failed to restore the saved queue', { stage: run.stage }, err);
  recordQueueRestoreFailure(stores.health, run.stage);
  if (run.stage === 'native') {
    reportUnbackedRebuild(session, run.queue, run.rebuiltGeneration, err);
  }
}

export async function restoreSavedQueue(
  session: NativeSession,
  queue: QueueStoreAccess,
  markPlaceholder: MarkPlaceholder,
): Promise<void> {
  const run = startRun(queue);
  try {
    await runRestore(session, markPlaceholder, run);
  } catch (err) {
    reportRestoreFailure(session, run, err);
  } finally {
    clearUnbackedPlaceholder(queue, run.placeholderGeneration, run.stage);
  }
}
