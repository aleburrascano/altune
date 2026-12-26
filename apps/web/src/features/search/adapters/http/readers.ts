import type { HitKind, HitSource, SourceLink } from '@features/search/core/hit';
import { UNKNOWN_PROVIDER } from '@features/search/core/providers';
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
