import type { TrackId } from '@shared/catalog';
import type { WireSchemas } from '@shared/wire';

export type SyncedLine = WireSchemas['SyncedLineDTO'];

export type Lyrics = Omit<WireSchemas['LyricsResponseDTO'], 'degraded'>;

export interface LyricsQuery {
  title: string;
  subtitle?: string;
}

export interface ResolvedAudio {
  trackId: TrackId;
  url: string;
  version: string;
}
