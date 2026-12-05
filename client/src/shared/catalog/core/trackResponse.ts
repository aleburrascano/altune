import type { TrackId } from '@shared/catalog/core/ids';

export const ACQUISITION_STATUSES = ['pending', 'ready', 'failed'] as const;
export type AcquisitionStatus = (typeof ACQUISITION_STATUSES)[number];

export function parseAcquisitionStatus(value: unknown): AcquisitionStatus | null {
  return ACQUISITION_STATUSES.find((status) => status === value) ?? null;
}

export interface FeaturedArtist {
  readonly name: string;
  readonly mbid: string | null;
  readonly deezer_id: number | null;
}

export interface PendingAcquisition {
  readonly acquisition_status: 'pending';
  readonly failure_reason: null;
  readonly failure_message?: null;
}

export interface ReadyAcquisition {
  readonly acquisition_status: 'ready';
  readonly failure_reason: null;
  readonly failure_message?: null;
}

export interface FailedAcquisition {
  readonly acquisition_status: 'failed';
  readonly failure_reason: string | null;
  readonly failure_message?: string | null;
}

export type TrackAcquisition = PendingAcquisition | ReadyAcquisition | FailedAcquisition;

export interface TrackFields {
  readonly id: TrackId;
  readonly title: string;
  readonly artist: string;
  readonly identity_key: string;
  readonly album: string | null;
  readonly duration_seconds: number | null;
  readonly added_at: string;
  readonly artwork_url: string | null;
  readonly year: number | null;
  readonly genre: string | null;
  readonly track_number: number | null;
  readonly album_artist: string | null;
  readonly isrc: string | null;
  readonly audio_ref?: string | null;
  readonly featured_artists?: readonly FeaturedArtist[];
}

export type TrackResponse = TrackFields & TrackAcquisition;

export interface CreateTrackRequest {
  readonly title: string;
  readonly artist: string;
  readonly album: string | null;
  readonly duration_seconds: number | null;
  readonly artwork_url: string | null;
  readonly isrc: string | null;
  readonly year: number | null;
  readonly genre: string | null;
  readonly album_artist: string | null;
  readonly track_number: number | null;
  readonly featured_artists?: readonly FeaturedArtist[];
  readonly source_url?: string | null;
  readonly mbid?: string | undefined;
  readonly explicit?: boolean | undefined;
  readonly sources?: readonly CatalogSourceRef[] | undefined;
}

export interface CatalogSourceRef {
  readonly provider: string;
  readonly external_id: string;
}

export interface ListTracksResponse {
  readonly items: readonly TrackResponse[];
  readonly total: number;
  readonly limit: number;
  readonly offset: number;
  readonly has_more: boolean;
}
