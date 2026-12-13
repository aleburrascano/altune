import { strings } from '@generated/strings';

export interface SyncedLine {
  readonly line: string;
  readonly milliseconds: number;
  readonly durationMs: number;
}

export interface Lyrics {
  readonly plain: string;
  readonly syncedLines: readonly SyncedLine[];
  readonly writers: readonly string[];
  readonly copyright: string;
  readonly degraded: boolean;
}

export interface LyricsRequest {
  readonly title: string;
  readonly artist: string;
}

export type LyricsView = 'loading' | 'error' | 'unavailable' | 'synced' | 'plain';

export interface LyricsState {
  readonly loading: boolean;
  readonly failed: boolean;
  readonly lyrics: Lyrics | null;
}

const INSTRUMENTAL_MARK = '♪';

export const SKELETON_LINE_COUNT = 6;

export function activeLineIndex(lines: readonly SyncedLine[], positionMs: number): number {
  let active = -1;
  if (Number.isNaN(positionMs)) return active;
  for (const [index, line] of lines.entries()) {
    if (!Number.isFinite(line.milliseconds)) continue;
    if (line.milliseconds > positionMs) break;
    active = index;
  }
  const current = lines[active];
  if (current !== undefined && current.durationMs > 0) {
    return positionMs >= current.milliseconds + current.durationMs ? -1 : active;
  }
  return active;
}

export function lyricsView(state: LyricsState): LyricsView {
  if (state.loading) return 'loading';
  if (state.failed) return 'error';
  if ((state.lyrics?.syncedLines.length ?? 0) > 0) return 'synced';
  if ((state.lyrics?.plain.trim().length ?? 0) > 0) return 'plain';
  return 'unavailable';
}

export function lineText(line: SyncedLine): string {
  return line.line.length > 0 ? line.line : INSTRUMENTAL_MARK;
}

export function lineLabel(line: SyncedLine): string {
  return line.line.length > 0 ? line.line : strings.playback.lyrics.instrumental.label;
}
