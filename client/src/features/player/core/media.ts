import type { TrackId } from '@shared/catalog';

export interface SyncedLine {
  timecode: string;
  line: string;
  milliseconds: number;
  duration: number;
}

export interface Lyrics {
  plain: string;
  synced_lines: readonly SyncedLine[];
  writers: readonly string[];
  copyright: string;
}

export interface LyricsQuery {
  title: string;
  subtitle?: string;
}

export interface ResolvedAudio {
  trackId: TrackId;
  url: string;
  version: string;
}
