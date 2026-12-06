import type { TrackId } from '@shared/catalog/core/ids';
import type { Optional, Override, Present, WireSchemas } from '@shared/wire';

type Dto = WireSchemas['TrackDTO'];

export type AcquisitionStatus = WireSchemas['AcquisitionStatusName'];

export const ACQUISITION_STATUSES = [
  'pending',
  'ready',
  'failed',
] as const satisfies readonly AcquisitionStatus[];

export function parseAcquisitionStatus(value: unknown): AcquisitionStatus | null {
  return ACQUISITION_STATUSES.find((status) => status === value) ?? null;
}

export type FeaturedArtist = Required<WireSchemas['FeaturedArtistDTO']>;

type AcquisitionBase = Present<
  Pick<Dto, 'acquisition_status' | 'failure_reason' | 'failure_message'>,
  'failure_reason'
>;

type AcquisitionAs<
  S extends AcquisitionStatus,
  R extends AcquisitionBase['failure_reason'],
> = Override<Override<AcquisitionBase, 'acquisition_status', S>, 'failure_reason', R>;

export type PendingAcquisition = Override<AcquisitionAs<'pending', null>, 'failure_message', null>;

export type ReadyAcquisition = Override<AcquisitionAs<'ready', null>, 'failure_message', null>;

export type FailedAcquisition = AcquisitionAs<'failed', string | null>;

export type TrackAcquisition = PendingAcquisition | ReadyAcquisition | FailedAcquisition;

type TrackWithoutAcquisition = Omit<
  Dto,
  'acquisition_status' | 'failure_reason' | 'failure_message'
>;

export type TrackFields = Override<
  Override<
    Present<TrackWithoutAcquisition, 'album_artist' | 'genre' | 'isrc' | 'track_number' | 'year'>,
    'id',
    TrackId
  >,
  'featured_artists',
  readonly FeaturedArtist[]
>;

export type TrackResponse = TrackFields & TrackAcquisition;

export type CatalogSourceRef = Required<WireSchemas['CatalogSourceRequest']>;

type CreateRequestDto = WireSchemas['CreateTrackRequest'];
type CreateRequestRequired =
  | 'title'
  | 'artist'
  | 'album'
  | 'duration_seconds'
  | 'artwork_url'
  | 'isrc'
  | 'year'
  | 'genre'
  | 'album_artist'
  | 'track_number';

export type CreateTrackRequest = Optional<
  Present<
    Override<CreateRequestDto, 'featured_artists', readonly FeaturedArtist[]>,
    CreateRequestRequired
  >,
  Exclude<keyof CreateRequestDto, CreateRequestRequired>
>;

export type ListTracksResponse = Override<
  WireSchemas['ListTracksResponse'],
  'items',
  readonly TrackResponse[]
>;
