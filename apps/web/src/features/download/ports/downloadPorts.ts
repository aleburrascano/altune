import type { ListedTrack } from '@features/download/core/lifecycle';
import type { RetryOutcome } from '@features/download/core/retry';
import type { TrackStatusReport } from '@features/download/core/statusReport';
import type { components } from '@generated/wire.generated';
import type { ApiError } from '@shared/failure';

type Schemas = components['schemas'];

type LibraryEventName = Schemas[
  | 'TrackAddedToLibraryFrame'
  | 'TrackAddedToPlaylistFrame'
  | 'TracksAddedToPlaylistFrame'
  | 'TrackRemovedFromPlaylistFrame'
  | 'TracksRemovedFromPlaylistFrame'
  | 'PlaylistCreatedFrame'
  | 'PlaylistDeletedFrame'
  | 'PlaylistRenamedFrame'
  | 'PlaylistReorderedFrame']['event'];

export interface StreamRequest {
  readonly lastEventId: string;
  readonly signal: AbortSignal;
}

export type StreamOpening =
  | { readonly kind: 'open'; readonly chunks: AsyncIterable<string> }
  | { readonly kind: 'refused'; readonly error: ApiError };

export interface StreamOpener {
  open(request: StreamRequest): Promise<StreamOpening>;
}

export interface DownloadLog {
  warn(message: string, ...details: readonly unknown[]): void;
}

export interface RunningTracks {
  readonly tracks: readonly ListedTrack[];
  readonly hasMore: boolean;
  readonly total?: number | null;
}

export interface AcquisitionPort {
  retry(trackId: string, isOver: () => boolean): Promise<RetryOutcome>;
  status(trackId: string, isOver: () => boolean): Promise<TrackStatusReport>;
  running(): Promise<RunningTracks>;
}

export interface LibraryFrame {
  readonly event: LibraryEventName;
  readonly data: Readonly<Record<string, unknown>>;
}
