import type { SyncedLine } from '@features/playback/core/media';

export function activeLineIndex(lines: readonly SyncedLine[], positionMs: number): number {
  let active = -1;
  if (Number.isNaN(positionMs)) return active;
  for (let i = 0; i < lines.length; i += 1) {
    const line = lines[i];
    if (line === undefined) break;
    const ms = line.milliseconds;
    if (!Number.isFinite(ms)) continue;
    if (ms > positionMs) break;
    active = i;
  }
  return active;
}

export type LyricsView = 'loading' | 'error' | 'unavailable' | 'synced' | 'plain';

interface LyricsViewInput {
  isLoading: boolean;
  isError: boolean;
  plain: string;
  syncedCount: number;
}

export function _lyricsView(input: LyricsViewInput): LyricsView {
  if (input.isLoading) return 'loading';
  if (input.isError) return 'error';
  if (input.syncedCount > 0) return 'synced';
  if (input.plain.trim().length > 0) return 'plain';
  return 'unavailable';
}
