import type {
  FeaturedArtist,
  FeaturedRole,
  HitKind,
  HitSource,
  OwnedStatus,
  SourceLink,
} from '@features/search/core/hit';
import { UNKNOWN_PROVIDER } from '@features/search/core/providers';
import type { Fields } from '@shared/apiClient';
import { fieldsOf, listOrNone, oneOf, textOf, textOrNull } from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

const HIT_KINDS: readonly HitKind[] = ['track', 'album', 'artist', 'playlist', 'other'];
const OWNED_STATUSES: readonly OwnedStatus[] = ['pending', 'ready', 'failed', 'unknown'];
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

export function acquisitionOf(value: unknown): OwnedStatus {
  return oneOf(value, OWNED_STATUSES, 'unknown');
}

export function ownedStatusOf(extras: Fields, at: string): OwnedStatus | null {
  if (textOrNull(extras.owned_track_id, `${at}.owned_track_id`) === null) return null;
  return acquisitionOf(extras.owned_acquisition_status);
}

export function optionalFields(value: unknown, at: string): Fields {
  return value === undefined || value === null ? NO_FIELDS : fieldsOf(value, at);
}
