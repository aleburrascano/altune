import { optionalFields, ownedStatusOf, parseLinks } from '@features/search/adapters/http/readers';
import type { HitSource } from '@features/search/core/hit';
import { isKnownProvider } from '@features/search/core/providers';
import type {
  UnreleasedHit,
  UnreleasedList,
  UnreleasedVersion,
} from '@features/search/core/unreleased';
import type { ApiClient } from '@shared/apiClient';
import {
  fieldsOf,
  flagOf,
  flagOrNull,
  listOf,
  listOrNone,
  numberOrNull,
  route,
  textOf,
  textOrNull,
} from '@shared/apiClient';
import { webUrlOrNull } from '@shared/ui';

function parseVersion(value: unknown, at: string): UnreleasedVersion {
  const fields = fieldsOf(value, at);
  const extras = optionalFields(fields.extras, `${at}.extras`);
  return {
    title: textOf(fields.title, `${at}.title`),
    label: textOrNull(fields.label, `${at}.label`),
    quality: textOrNull(fields.quality, `${at}.quality`),
    openUrl: webUrlOrNull(textOrNull(fields.open_url, `${at}.open_url`)),
    openHost: textOrNull(fields.open_host, `${at}.open_host`),
    audioLinks: parseLinks(fields.audio_links, `${at}.audio_links`),
    durationSeconds: numberOrNull(extras.duration, `${at}.extras.duration`),
    releaseDate: textOrNull(extras.release_date, `${at}.extras.release_date`),
  };
}

function artistNameOf(value: unknown, at: string): string | null {
  if (value === undefined || value === null) return null;
  return textOf(fieldsOf(value, at).name, `${at}.name`);
}

function parseAudioLink(value: unknown, at: string): HitSource | null {
  const fields = fieldsOf(value, at);
  const provider = textOf(fields.provider, `${at}.provider`);
  const externalId = textOf(fields.external_id, `${at}.external_id`);
  const url = textOf(fields.url, `${at}.url`);
  if (!isKnownProvider(provider) || externalId === '' || url === '') return null;
  return { provider, externalId };
}

function parseAudioLinks(value: unknown, at: string): readonly HitSource[] {
  return listOf(value, at, parseAudioLink).filter((link) => link !== null);
}

function parseUnreleasedHit(value: unknown, at: string): UnreleasedHit {
  const fields = fieldsOf(value, at);
  const extras = optionalFields(fields.extras, `${at}.extras`);
  return {
    geniusUrl: webUrlOrNull(textOrNull(fields.genius_url, `${at}.genius_url`)),
    hasMedia: flagOrNull(fields.has_media, `${at}.has_media`),
    bestVersionTitle: textOrNull(fields.best_version_title, `${at}.best_version_title`),
    audioLinks: parseAudioLinks(fields.audio_links, `${at}.audio_links`),
    ownedTrackId: textOrNull(extras.owned_track_id, `${at}.extras.owned_track_id`),
    ownedStatus: ownedStatusOf(extras, `${at}.extras`),
    identityKey: textOf(fields.identity_key, `${at}.identity_key`),
    title: textOf(fields.title, `${at}.title`),
    artistName: artistNameOf(fields.artist, `${at}.artist`),
    coverUrl: webUrlOrNull(textOrNull(fields.cover_url, `${at}.cover_url`)),
    releaseDate: textOrNull(fields.release_date, `${at}.release_date`),
    quality: textOrNull(fields.quality, `${at}.quality`),
    versions: listOrNone(fields.versions, `${at}.versions`, parseVersion),
    openUrl: webUrlOrNull(textOrNull(fields.open_url, `${at}.open_url`)),
    openHost: textOrNull(fields.open_host, `${at}.open_host`),
    offStreaming: flagOf(fields.off_streaming, `${at}.off_streaming`),
  };
}

function parseUnreleasedSearch(value: unknown): readonly UnreleasedHit[] {
  const fields = fieldsOf(value, 'unreleased');
  return listOf(fields.items, 'unreleased.items', parseUnreleasedHit);
}

function parseUnreleasedList(value: unknown): UnreleasedList {
  const fields = fieldsOf(value, 'unreleased');
  return {
    items: listOf(fields.items, 'unreleased.items', parseUnreleasedHit),
    pending: flagOf(fields.pending, 'unreleased.pending'),
  };
}

export async function searchUnreleased(
  client: ApiClient,
  q: string,
  signal: AbortSignal | undefined,
): Promise<readonly UnreleasedHit[]> {
  return parseUnreleasedSearch(
    await client.get(route('/v1/discovery/unreleased/search'), { q }, signal),
  );
}

export interface ArtistUnreleasedRequest {
  readonly source: HitSource;
  readonly artistName: string;
  readonly q: string;
}

export async function artistUnreleased(
  client: ApiClient,
  { source, artistName, q }: ArtistUnreleasedRequest,
  signal: AbortSignal | undefined,
): Promise<UnreleasedList> {
  return parseUnreleasedList(
    await client.get(
      route('/v1/discovery/artists/{provider}/{externalId}/unreleased', source),
      { name: artistName, q: q === '' ? undefined : q },
      signal,
    ),
  );
}
