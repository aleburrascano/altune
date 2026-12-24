import type {
  FeaturedArtist,
  FeaturedRole,
  HitKind,
  HitSource,
  SourceLink,
} from '@features/search/core/hit';
import { UNKNOWN_PROVIDER } from '@features/search/core/providers';
import type { Fields } from '@shared/apiClient';
import { fieldsOf, listOrNone, numberOf, oneOf, textOf, textOrNull } from '@shared/apiClient';
import type { AcquisitionStatus } from '@shared/ui';
import { webUrlOrNull } from '@shared/ui';

const HIT_KINDS: readonly HitKind[] = ['track', 'album', 'artist', 'playlist', 'other'];
const ACQUISITION_STATUSES: readonly AcquisitionStatus[] = [
  'pending',
  'ready',
  'failed',
  'unknown',
];
const FEATURED_ROLES: readonly FeaturedRole[] = ['featured', 'unknown'];
const NO_FIELDS: Fields = Object.freeze({});

export function hitKindOf(value: unknown): HitKind {
  return oneOf(value, HIT_KINDS, 'other');
}

export function parseSource(value: unknown, at: string): HitSource {
  const fields = fieldsOf(value, at);
  return {
    provider: textOf(fields.provider, `${at}.provider`),
    externalId: textOf(fields.external_id, `${at}.external_id`),
  };
}

export function parseFeaturedArtist(value: unknown, at: string): FeaturedArtist {
  const fields = fieldsOf(value, at);
  return {
    name: textOf(fields.name, `${at}.name`),
    role: oneOf(fields.role, FEATURED_ROLES, 'unknown'),
  };
}

function parseLink(value: unknown, at: string): SourceLink | null {
  const fields = fieldsOf(value, at);
  const url = webUrlOrNull(textOrNull(fields.url, `${at}.url`));
  const provider = textOf(fields.provider, `${at}.provider`);
  return url === null || provider === UNKNOWN_PROVIDER ? null : { provider, url };
}

export function parseLinks(value: unknown, at: string): readonly SourceLink[] {
  return listOrNone(value, at, parseLink).filter((link) => link !== null);
}

export function acquisitionStatusOf(value: unknown): AcquisitionStatus {
  return oneOf(value, ACQUISITION_STATUSES, 'unknown');
}

export interface OwnedTrack {
  readonly trackId: string;
  readonly status: AcquisitionStatus;
}

export function parseOwned(value: unknown, at: string): OwnedTrack | null {
  if (value === undefined || value === null) return null;
  const fields = fieldsOf(value, at);
  return {
    trackId: textOf(fields.track_id, `${at}.track_id`),
    status: acquisitionStatusOf(fields.status),
  };
}

export function ownedStatusOf(extras: Fields, at: string): AcquisitionStatus | null {
  if (textOrNull(extras.owned_track_id, `${at}.owned_track_id`) === null) return null;
  return acquisitionStatusOf(extras.owned_acquisition_status);
}

export interface Rating {
  readonly value: number;
  readonly votes: number;
}

export function parseRating(value: unknown, at: string): Rating | null {
  if (value === undefined || value === null) return null;
  const fields = fieldsOf(value, at);
  return {
    value: numberOf(fields.value, `${at}.value`),
    votes: numberOf(fields.votes, `${at}.votes`),
  };
}

export function optionalFields(value: unknown, at: string): Fields {
  return value === undefined || value === null ? NO_FIELDS : fieldsOf(value, at);
}
