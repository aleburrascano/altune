export interface SyncedLine {
  timecode: string;
  line: string;
  milliseconds: number;
  duration: number;
}

export interface Lyrics {
  plain: string;
  synced_lines: SyncedLine[];
  writers: string[];
  copyright: string;
}

export interface LyricsQuery {
  title: string;
  subtitle?: string;
}

export interface ResolvedAudio {
  trackId: string;
  url: string;
  version: string;
}
