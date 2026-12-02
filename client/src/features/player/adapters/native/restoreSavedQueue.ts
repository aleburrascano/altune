import { playerQueue, playbackPort } from '@features/player/core/playerRuntime';
import { asRepeatMode, type SavedQueue } from '@features/player/core/savedQueue';
import { type TrackResponse, canPlay, orderedQueueTracks } from '@shared/catalog';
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

function userTookOver(owned: number): boolean {
  return playerQueue().store.getState().generation !== owned;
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

function rebuildSavedQueue(saved: SavedQueue, home: readonly TrackResponse[]): RungOutcome {
  const trackMap = new Map<string, TrackResponse>(home.map((t) => [t.id, t]));
  const isReady = (id: string): boolean => canPlay(trackMap.get(id)?.acquisition_status);
  const source = saved.source;
  warnOnSavedTracksMissingFromLibrary(saved, trackMap);

  return rebuildOnFirstWorkingRungReportingCurrent(saved, trackMap, isReady, source);
}

function applyRepeatMode(wireRepeatMode: string): void {
  const repeatMode = asRepeatMode(wireRepeatMode);
  if (repeatMode === 'all' || repeatMode === 'one') {
    playerQueue().store.getState().setRepeatMode(repeatMode);
  }
}

async function resumeNativeQueue(positionMs: number): Promise<void> {
  const owned = playerQueue().store.getState().generation;
  const s = playerQueue().store.getState();
  if (!s.currentTrack() || userTookOver(owned)) return;

  await loadNativeQueue(orderedQueueTracks(s), s.currentIndex, {
    autoplay: false,
    startPositionMs: positionMs,
  });
}

function clearUnbackedPlaceholder(
  placeholderGeneration: number | null,
  stage: QueueRestoreStage,
): void {
  if (placeholderGeneration == null) return;
  if (playerQueue().store.getState().generation !== placeholderGeneration) return;
  playerQueue().store.getState().clearQueue();
  warn('[playback] cleared the unbacked resume placeholder', { stage });
}

function reportUnbackedRebuild(rebuiltGeneration: number | null, err: unknown): void {
  const queue = playerQueue().store.getState();
  if (rebuiltGeneration == null || queue.generation !== rebuiltGeneration) return;
  const current = queue.currentTrack();
  if (current) reportLoadFailure(current, err);
}

type MarkPlaceholder = (generation: number) => void;
type Home = readonly TrackResponse[];

interface RestoreRun {
  stage: QueueRestoreStage;
  owned: number;
  placeholderGeneration: number | null;
  rebuiltGeneration: number | null;
}

function startRun(): RestoreRun {
  const owned = playerQueue().store.getState().generation;
  return { stage: 'fetch', owned, placeholderGeneration: null, rebuiltGeneration: null };
}

async function readSavedQueue(owned: number): Promise<SavedQueue | null> {
  const parsed = await playbackPort().getQueueState();
  if (!parsed.ok) {
    warn(`[playback] rejected a malformed saved queue state: ${parsed.error.message}`);
    recordQueueStateRejected();
    return null;
  }
  if (!parsed.value.trackIds.length || userTookOver(owned)) return null;
  return parsed.value;
}

function showPlaceholder(saved: SavedQueue, run: RestoreRun, mark: MarkPlaceholder): void {
  run.stage = 'placeholder';
  const generation = showSavedTrackWhileRehydrating(saved);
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
  if (!items.length || userTookOver(run.owned)) return null;
  return capLosesSavedTracks(saved, items, truncated) ? null : items;
}

function applyRebuilt(saved: SavedQueue, resumeMs: number): void {
  playerQueue().store.getState().setResumePosition(resumeMs);
  applyRepeatMode(saved.repeatMode);
}

function rebuildAndApply(saved: SavedQueue, home: Home, run: RestoreRun): number | null {
  run.stage = 'rebuild';
  const rebuilt = rebuildSavedQueue(saved, home);
  if (rebuilt.rung === 'exhausted') return null;
  const resumeMs = rebuilt.currentFound ? saved.positionMs : 0;
  applyRebuilt(saved, resumeMs);
  run.rebuiltGeneration = playerQueue().store.getState().generation;
  return resumeMs;
}

async function rebuildAndResume(saved: SavedQueue, home: Home, run: RestoreRun): Promise<void> {
  const resumeMs = rebuildAndApply(saved, home, run);
  if (resumeMs == null) return;
  run.stage = 'native';
  await resumeNativeQueue(resumeMs);
}

async function runRestore(mark: MarkPlaceholder, run: RestoreRun): Promise<void> {
  const saved = await readSavedQueue(run.owned);
  if (!saved) return;
  showPlaceholder(saved, run, mark);
  const home = await readLibrary(saved, run);
  if (home) await rebuildAndResume(saved, home, run);
}

function reportRestoreFailure(run: RestoreRun, err: unknown): void {
  warnPlayback('failed to restore the saved queue', { stage: run.stage }, err);
  recordQueueRestoreFailure(run.stage);
  if (run.stage === 'native') reportUnbackedRebuild(run.rebuiltGeneration, err);
}

export async function restoreSavedQueue(markPlaceholder: MarkPlaceholder): Promise<void> {
  const run = startRun();
  try {
    await runRestore(markPlaceholder, run);
  } catch (err) {
    reportRestoreFailure(run, err);
  } finally {
    clearUnbackedPlaceholder(run.placeholderGeneration, run.stage);
  }
}
