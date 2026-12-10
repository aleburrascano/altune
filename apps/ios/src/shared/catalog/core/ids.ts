import { ContractError, fail, ok, type Result } from '@shared/failure';
import type { Override, WireSchemas } from '@shared/wire';

declare const trackIdBrand: unique symbol;
export type TrackId = string & { readonly [trackIdBrand]: true };

declare const playlistIdBrand: unique symbol;
export type PlaylistId = string & { readonly [playlistIdBrand]: true };

declare const favoriteKeyBrand: unique symbol;
export type FavoriteKey = string & { readonly [favoriteKeyBrand]: true };

declare const userIdBrand: unique symbol;
export type UserId = string & { readonly [userIdBrand]: true };

const SAFE_ID_FORMAT = /^[A-Za-z0-9_-]{1,128}$/;

const RESERVED_OBJECT_KEYS: ReadonlySet<string> = new Set([
  '__proto__',
  'constructor',
  'prototype',
]);

export function isSafeId(value: string): boolean {
  return SAFE_ID_FORMAT.test(value) && !RESERVED_OBJECT_KEYS.has(value);
}

export interface InvalidTrackId {
  readonly kind: 'invalid-track-id';
  readonly value: string;
}

export type TrackIdResult = Result<TrackId, InvalidTrackId>;

export function parseTrackId(value: string): TrackIdResult {
  return isSafeId(value) ? ok(value as TrackId) : fail({ kind: 'invalid-track-id', value });
}

export const OPTIMISTIC_TRACK_ID_PREFIX = 'optimistic-';

const MAX_OPTIMISTIC_ID_LENGTH = 512;

export function asOptimisticTrackId(identityKey: string): TrackId {
  const id = `${OPTIMISTIC_TRACK_ID_PREFIX}${identityKey}`;
  if (identityKey === '' || id.length > MAX_OPTIMISTIC_ID_LENGTH) {
    throw new ContractError('TrackId', 'not a valid optimistic id');
  }
  return id as TrackId;
}

export function parseTrackIds(values: readonly string[]): TrackId[] {
  const ids: TrackId[] = [];
  for (const value of values) {
    const parsed = parseTrackId(value);
    if (parsed.ok) ids.push(parsed.value);
  }
  return ids;
}

export function asTrackId(value: string): TrackId {
  const parsed = parseTrackId(value);
  if (!parsed.ok) throw new ContractError('TrackId', 'not a valid id shape');
  return parsed.value;
}

export interface InvalidPlaylistId {
  readonly kind: 'invalid-playlist-id';
  readonly value: string;
}

export type PlaylistIdResult = Result<PlaylistId, InvalidPlaylistId>;

export function parsePlaylistId(value: string): PlaylistIdResult {
  return isSafeId(value) ? ok(value as PlaylistId) : fail({ kind: 'invalid-playlist-id', value });
}

export function asPlaylistId(value: string): PlaylistId {
  const parsed = parsePlaylistId(value);
  if (!parsed.ok) throw new ContractError('PlaylistId', 'not a valid id shape');
  return parsed.value;
}

export function userIdOrNull(value: unknown): UserId | null {
  return typeof value === 'string' && isSafeId(value) ? (value as UserId) : null;
}

export function asUserId(value: string): UserId {
  const parsed = userIdOrNull(value);
  if (parsed === null) throw new ContractError('UserId', 'not a valid id shape');
  return parsed;
}

export function idPathSegment(id: TrackId | PlaylistId): string {
  if (!isSafeId(id)) throw new ContractError('IdPathSegment', 'not a safe URL path segment');
  return encodeURIComponent(id);
}

const MAX_FAVORITE_KEY_LENGTH = 512;

export function asFavoriteKey(value: string): FavoriteKey {
  if (value.length === 0 || value.length > MAX_FAVORITE_KEY_LENGTH) {
    throw new ContractError('FavoriteKey', 'not a valid favorite key');
  }
  return value as FavoriteKey;
}

type ProviderIdPair = Override<
  Pick<WireSchemas['SourceRefDTO'], 'provider' | 'external_id'>,
  'provider',
  string
>;

export function sourceIdList(sources: readonly ProviderIdPair[]): string {
  return sources.map((s) => `${s.provider}:${s.external_id}`).join(',');
}
