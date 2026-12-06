import { ContractError, fail, ok, type Result } from '@shared/failure';
import { warn } from '@shared/log';
import { clampLimit } from '@shared/apiClient/core/endpointLimits';
import { parseDiscoveryResult } from '@shared/apiClient/adapters/discovery';
import { emptyKeyReporter } from '@shared/apiClient/adapters/emptyFavoriteKey';
import { PROVIDER_STATUSES, sourceIdList } from '@shared/catalog';
import {
  setQueryParam,
  signalInit,
  withQuery,
  type ApiClient,
} from '@shared/apiClient/adapters/http';
import { LONG_REQUEST_TIMEOUT_MS } from '@shared/apiConfig';
import {
  asArray,
  parseArray,
  asBoolean,
  asHttpsUrl,
  asNumber,
  asRecord,
  asString,
  conformsTo,
  isRecord,
  member,
  nullableBoolean,
  nullableNumber,
  nullableString,
} from '@shared/apiClient/core/wireDecoders';
import type { components } from '@shared/apiClient/core/wire.generated';
import type {
  DiscoveryKind,
  DiscoveryProviderStatus,
  DiscoveryResult,
  DiscoverySource,
} from '@shared/catalog';

type Schemas = components['schemas'];

const asWireContentFetch =
  conformsTo<Pick<Schemas['ContentFetchResponseDTO'], 'provider_name' | 'status'>>();
const asWireEnrichment = conformsTo<Omit<Schemas['EnrichmentResponseDTO'], 'degraded'>>();
const asWireDeezerEnrichment =
  conformsTo<Omit<Schemas['DeezerEnrichmentResponseDTO'], 'degraded' | 'featured_artists'>>();
const asWireAudioLink = conformsTo<Schemas['AudioLinkDTO']>();
const asWireUnreleasedIdentity =
  conformsTo<
    Pick<Schemas['UnreleasedItemDTO'], 'genius_id' | 'tracker_key' | 'title' | 'genius_url'>
  >();

function discoveryEntityPath(
  kind: 'albums' | 'artists' | 'tracks',
  provider: string,
  externalId: string,
  tail: string,
): string {
  return `/v1/discovery/${kind}/${encodeURIComponent(provider)}/${encodeURIComponent(externalId)}/${tail}`;
}

export interface ContentFetchResponse {
  items: readonly DiscoveryResult[];
  provider_name: string;
  status: DiscoveryProviderStatus;
}

function parseStringArray(value: unknown, at: string): string[] {
  return parseArray(value, at, asString);
}

function parseStringMap(value: unknown, at: string): Record<string, string> {
  const record = asRecord(value, at);
  return Object.fromEntries(
    Object.entries(record).map(([key, item]) => [key, asString(item, `${at}.${key}`)]),
  );
}

function parseContentItems(value: unknown, at: string): DiscoveryResult[] {
  const reportEmptyKey = emptyKeyReporter();
  return parseArray(value, at, (item, itemAt) =>
    parseDiscoveryResult(item, itemAt, reportEmptyKey),
  );
}

function parseContentFetchResponse(
  value: unknown,
  at = 'ContentFetchResponse',
): ContentFetchResponse {
  const r = asRecord(value, at);
  return {
    ...asWireContentFetch({
      provider_name: asString(r.provider_name, `${at}.provider_name`),
      status: member(r.status, PROVIDER_STATUSES, `${at}.status`),
    }),
    items: parseContentItems(r.items, `${at}.items`),
  };
}

function setIdsParam(
  params: URLSearchParams,
  knownIds: readonly DiscoverySource[] | undefined,
): void {
  if (knownIds !== undefined && knownIds.length > 0) params.set('ids', sourceIdList(knownIds));
}

export interface AlbumTracksRequest {
  provider: string;
  externalId: string;
  limit?: number | undefined;
  albumTitle?: string | undefined;
  albumArtist?: string | undefined;
  mbExternalId?: string | undefined;
  knownIds?: readonly DiscoverySource[] | undefined;
  signal?: AbortSignal | undefined;
}

export interface EnrichmentResponse {
  has_content: boolean;
  mbid: string;
  genres: readonly string[];
  year: number;
  rating: number;
  rating_votes: number;
  primary_type: string;
  secondary_types: readonly string[];
  external_ids: Record<string, string>;
  artwork_url: string;
}

function parseEnrichmentResponse(value: unknown, at = 'EnrichmentResponse'): EnrichmentResponse {
  const r = asRecord(value, at);
  return asWireEnrichment({
    has_content: asBoolean(r.has_content, `${at}.has_content`),
    mbid: asString(r.mbid, `${at}.mbid`),
    genres: parseStringArray(r.genres, `${at}.genres`),
    year: asNumber(r.year, `${at}.year`),
    rating: asNumber(r.rating, `${at}.rating`),
    rating_votes: asNumber(r.rating_votes, `${at}.rating_votes`),
    primary_type: asString(r.primary_type, `${at}.primary_type`),
    secondary_types: parseStringArray(r.secondary_types, `${at}.secondary_types`),
    external_ids: parseStringMap(r.external_ids, `${at}.external_ids`),
    artwork_url: asString(r.artwork_url, `${at}.artwork_url`),
  });
}

function kindTitleQs(
  kind: DiscoveryKind,
  title: string,
  subtitle?: string | null,
): URLSearchParams {
  const qs = new URLSearchParams({ kind, title });
  setQueryParam(qs, 'subtitle', subtitle);
  return qs;
}

export interface DeezerEnrichmentResponse {
  has_content: boolean;
  bpm: number;
  gain: number;
  explicit: boolean;
  label: string;
  genres: readonly string[];
  upc: string;
  record_type: string;
  featured_artists?: readonly unknown[];
}

function parseDeezerEnrichmentResponse(
  value: unknown,
  at = 'DeezerEnrichmentResponse',
): DeezerEnrichmentResponse {
  const r = asRecord(value, at);
  return {
    ...asWireDeezerEnrichment({
      has_content: asBoolean(r.has_content, `${at}.has_content`),
      bpm: asNumber(r.bpm, `${at}.bpm`),
      gain: asNumber(r.gain, `${at}.gain`),
      explicit: asBoolean(r.explicit, `${at}.explicit`),
      label: asString(r.label, `${at}.label`),
      genres: parseStringArray(r.genres, `${at}.genres`),
      upc: asString(r.upc, `${at}.upc`),
      record_type: asString(r.record_type, `${at}.record_type`),
    }),
    ...optionalFeaturedArtists(r, at),
  };
}

interface FeaturedArtistsField {
  featured_artists?: readonly unknown[];
}

function optionalFeaturedArtists(r: Record<string, unknown>, at: string): FeaturedArtistsField {
  if (r.featured_artists == null) return {};
  return { featured_artists: asArray(r.featured_artists, `${at}.featured_artists`) };
}

export interface ArtistContentResponse {
  top_tracks: ContentFetchResponse;
  albums: ContentFetchResponse;
}

function parseArtistContentResponse(
  value: unknown,
  at = 'ArtistContentResponse',
): ArtistContentResponse {
  const r = asRecord(value, at);
  return {
    top_tracks: parseContentFetchResponse(r.top_tracks, `${at}.top_tracks`),
    albums: parseContentFetchResponse(r.albums, `${at}.albums`),
  };
}

export interface ArtistContentOptions {
  tracksLimit?: number;
  albumsLimit?: number;
  knownIds?: readonly DiscoverySource[];
}

const AUDIO_PROVIDER = /^[a-z][a-z0-9]{1,31}$/;

export interface UnreleasedAudioLink {
  provider: string;
  external_id: string;
  url: string;
}

export interface UnreleasedVersion {
  title: string;
  label: string | null;
  quality: string | null;
  audio_links: readonly UnreleasedAudioLink[];
  open_url: string | null;
  open_host: string | null;
  extras: Record<string, unknown>;
}

export interface UnreleasedTrack {
  key: string;
  genius_id: number | null;
  tracker_key: string | null;
  title: string;
  quality: string | null;
  quality_rank: number;
  cover_url: string | null;
  genius_url: string | null;
  release_date: string | null;
  has_media: boolean | null;
  off_streaming: boolean;
  audio_links: readonly UnreleasedAudioLink[];
  open_url: string | null;
  open_host: string | null;
  versions: readonly UnreleasedVersion[];
  best_version_title: string | null;
  identity_key: string;
  extras: Record<string, unknown>;
}

export interface UnreleasedTracksResponse {
  items: readonly UnreleasedTrack[];
  pending: boolean;
}

function nullableHttpsUrl(value: unknown, at: string): string | null {
  return value == null ? null : asHttpsUrl(value, at);
}

function unreleasedKey(geniusId: number | null, trackerKey: string | null, at: string): string {
  const key = trackerKey ?? (geniusId === null ? null : String(geniusId));
  if (key === null) throw new ContractError(at, 'expected a genius_id or a tracker_key');
  return key;
}

function parseUnreleasedIdentity(r: Record<string, unknown>, at: string) {
  const genius_id = nullableNumber(r.genius_id, `${at}.genius_id`);
  const tracker_key = nullableString(r.tracker_key, `${at}.tracker_key`);
  const key = unreleasedKey(genius_id, tracker_key, at);
  const genius_url = nullableHttpsUrl(r.genius_url, `${at}.genius_url`);
  const wire = asWireUnreleasedIdentity({
    genius_id,
    tracker_key,
    title: asString(r.title, `${at}.title`),
    genius_url,
  });
  return { key, ...wire };
}

function isAudioProvider(value: unknown): value is string {
  return typeof value === 'string' && AUDIO_PROVIDER.test(value);
}

function isNonEmptyString(value: unknown): value is string {
  return typeof value === 'string' && value !== '';
}

function isAudioLink(value: unknown): value is UnreleasedAudioLink {
  if (!isRecord(value) || !isAudioProvider(value.provider)) return false;
  return isNonEmptyString(value.external_id) && isNonEmptyString(value.url);
}

function toAudioLink({ provider, external_id, url }: UnreleasedAudioLink): UnreleasedAudioLink {
  return asWireAudioLink({ provider, external_id, url });
}

function parseAudioLinks(value: unknown): UnreleasedAudioLink[] {
  const links: UnreleasedAudioLink[] = [];
  if (!Array.isArray(value)) return links;
  for (const item of value) {
    if (isAudioLink(item)) links.push(toAudioLink(item));
  }
  return links;
}

const EXTRAS_FROM_A_SERVER_WITHOUT_OWNERSHIP: Readonly<Record<string, unknown>> = Object.freeze({});

function parseOwnershipExtras(value: unknown, at: string): Record<string, unknown> {
  return value === undefined ? EXTRAS_FROM_A_SERVER_WITHOUT_OWNERSHIP : asRecord(value, at);
}

function parseOpenUrl(value: unknown, at: string): Result<string | null, ContractError> {
  try {
    return ok(nullableHttpsUrl(value, at));
  } catch (error) {
    if (error instanceof ContractError) return fail(error);
    throw error;
  }
}

function openUrlOrNull(value: unknown, at: string): string | null {
  const parsed = parseOpenUrl(value, at);
  return parsed.ok ? parsed.value : null;
}

function optionalString(value: unknown): string | null {
  return isNonEmptyString(value) ? value : null;
}

const NO_VERSION_EXTRAS: Readonly<Record<string, unknown>> = Object.freeze({});

function versionExtras(value: unknown): Record<string, unknown> {
  return isRecord(value) ? value : NO_VERSION_EXTRAS;
}

function versionFields(r: Record<string, unknown>, title: string): UnreleasedVersion {
  const links = parseAudioLinks(r.audio_links);
  const open = { open_url: openUrlOrNull(r.open_url, 'UnreleasedVersion.open_url') };
  const text = { label: optionalString(r.label), quality: optionalString(r.quality) };
  const host = { open_host: optionalString(r.open_host) };
  return { title, ...text, audio_links: links, ...open, ...host, extras: versionExtras(r.extras) };
}

function toVersion(value: unknown): UnreleasedVersion | null {
  if (!isRecord(value) || !isNonEmptyString(value.title)) return null;
  return versionFields(value, value.title);
}

function parseVersions(value: unknown): UnreleasedVersion[] {
  const versions: UnreleasedVersion[] = [];
  if (!Array.isArray(value)) return versions;
  for (const item of value) {
    const version = toVersion(item);
    if (version !== null) versions.push(version);
  }
  return versions;
}

function lenientRank(value: unknown): number {
  return typeof value === 'number' && Number.isFinite(value) ? value : 0;
}

function parseUnreleasedDetails(r: Record<string, unknown>, at: string) {
  return {
    quality: nullableString(r.quality, `${at}.quality`),
    quality_rank: lenientRank(r.quality_rank),
    cover_url: nullableString(r.cover_url, `${at}.cover_url`),
    release_date: nullableString(r.release_date, `${at}.release_date`),
    has_media: nullableBoolean(r.has_media, `${at}.has_media`),
    off_streaming: nullableBoolean(r.off_streaming, `${at}.off_streaming`) === true,
    audio_links: parseAudioLinks(r.audio_links),
    open_url: openUrlOrNull(r.open_url, `${at}.open_url`),
    open_host: nullableString(r.open_host, `${at}.open_host`),
    versions: parseVersions(r.versions),
    best_version_title: optionalString(r.best_version_title),
    identity_key: asString(r.identity_key, `${at}.identity_key`),
    extras: parseOwnershipExtras(r.extras, `${at}.extras`),
  };
}

function parseUnreleasedTrack(value: unknown, at: string): UnreleasedTrack {
  const r = asRecord(value, at);
  return { ...parseUnreleasedIdentity(r, at), ...parseUnreleasedDetails(r, at) };
}

export interface UnreleasedTracksRequest {
  name: string;
  knownIds?: readonly DiscoverySource[];
}

function unreleasedParams({ name, knownIds }: UnreleasedTracksRequest): URLSearchParams {
  const params = new URLSearchParams({ name });
  setIdsParam(params, knownIds);
  return params;
}

type RowParser<T> = (value: unknown, at: string) => T;

function skipMalformed<T>(parse: RowParser<T>): RowParser<T | null> {
  return function parseOrSkip(value, at) {
    try {
      return parse(value, at);
    } catch (error) {
      warn('[api] skipped a malformed row', { at }, error);
      return null;
    }
  };
}

const parseUnreleasedRow = skipMalformed(parseUnreleasedTrack);

function isParsed<T>(row: T | null): row is T {
  return row !== null;
}

function parseUnreleasedTracksResponse(value: unknown): UnreleasedTracksResponse {
  const at = 'UnreleasedTracksResponse';
  const body = asRecord(value, at);
  const rows = parseArray(body.items, `${at}.items`, parseUnreleasedRow);
  return {
    items: rows.filter(isParsed),
    pending: nullableBoolean(body.pending, `${at}.pending`) === true,
  };
}

export interface UnreleasedArtist {
  provider: string;
  external_id: string;
  name: string;
}

export type UnreleasedSearchHit = UnreleasedTrack & { artist: UnreleasedArtist };

export interface UnreleasedSearchResponse {
  items: readonly UnreleasedSearchHit[];
}

function parseUnreleasedArtist(value: unknown, at: string): UnreleasedArtist {
  const r = asRecord(value, at);
  return {
    provider: asString(r.provider, `${at}.provider`),
    external_id: asString(r.external_id, `${at}.external_id`),
    name: asString(r.name, `${at}.name`),
  };
}

function parseUnreleasedHit(value: unknown, at: string): UnreleasedSearchHit {
  const track = parseUnreleasedTrack(value, at);
  return { ...track, artist: parseUnreleasedArtist(asRecord(value, at).artist, `${at}.artist`) };
}

const parseUnreleasedHitRow = skipMalformed(parseUnreleasedHit);

function parseUnreleasedSearchResponse(value: unknown): UnreleasedSearchResponse {
  const at = 'UnreleasedSearchResponse';
  const body = asRecord(value, at);
  const rows = parseArray(body.items, `${at}.items`, parseUnreleasedHitRow);
  return { items: rows.filter(isParsed) };
}

interface EnrichmentParams {
  kind: DiscoveryKind;
  title?: string | undefined;
  subtitle?: string | null | undefined;
  mbid?: string | undefined;
  signal?: AbortSignal | undefined;
}

interface DeezerEnrichmentParams {
  kind: DiscoveryKind;
  title: string;
  subtitle?: string | null | undefined;
  signal?: AbortSignal | undefined;
}

export function createEnrichmentApi({ apiFetch }: Pick<ApiClient, 'apiFetch'>) {
  async function getAlbumTracks({
    provider,
    externalId,
    limit,
    albumTitle,
    albumArtist,
    mbExternalId,
    knownIds,
    signal,
  }: AlbumTracksRequest): Promise<ContentFetchResponse> {
    const params = new URLSearchParams();
    if (limit !== undefined) params.set('limit', String(clampLimit('album_tracks', limit)));
    setQueryParam(params, 'title', albumTitle);
    setQueryParam(params, 'artist', albumArtist);
    setQueryParam(params, 'mbid', mbExternalId);
    setIdsParam(params, knownIds);
    const path = discoveryEntityPath('albums', provider, externalId, 'tracks');
    return parseContentFetchResponse(await apiFetch(withQuery(path, params), signalInit(signal)));
  }

  async function getRelatedTracks(
    provider: string,
    externalId: string,
    limit?: number,
    signal?: AbortSignal,
  ): Promise<ContentFetchResponse> {
    const params = new URLSearchParams();
    if (limit !== undefined) params.set('limit', String(clampLimit('related_tracks', limit)));
    const path = discoveryEntityPath('tracks', provider, externalId, 'related');
    return parseContentFetchResponse(await apiFetch(withQuery(path, params), signalInit(signal)));
  }

  async function getEnrichment(params: EnrichmentParams): Promise<EnrichmentResponse> {
    const qs = new URLSearchParams({ kind: params.kind });
    setQueryParam(qs, 'title', params.title);
    setQueryParam(qs, 'subtitle', params.subtitle);
    setQueryParam(qs, 'mbid', params.mbid);
    return parseEnrichmentResponse(
      await apiFetch(withQuery('/v1/discovery/enrichment', qs), signalInit(params.signal)),
    );
  }

  async function getDeezerEnrichment(
    params: DeezerEnrichmentParams,
  ): Promise<DeezerEnrichmentResponse> {
    return parseDeezerEnrichmentResponse(
      await apiFetch(
        withQuery(
          '/v1/discovery/enrichment/deezer',
          kindTitleQs(params.kind, params.title, params.subtitle),
        ),
        signalInit(params.signal),
      ),
    );
  }

  async function getArtistContent(
    provider: string,
    externalId: string,
    opts: ArtistContentOptions = {},
    signal?: AbortSignal,
  ): Promise<ArtistContentResponse> {
    const params = new URLSearchParams();
    if (opts.tracksLimit !== undefined)
      params.set('tracks_limit', String(clampLimit('artist_content_tracks', opts.tracksLimit)));
    if (opts.albumsLimit !== undefined)
      params.set('albums_limit', String(clampLimit('artist_content_albums', opts.albumsLimit)));
    setIdsParam(params, opts.knownIds);
    const path = discoveryEntityPath('artists', provider, externalId, 'content');
    return parseArtistContentResponse(await apiFetch(withQuery(path, params), signalInit(signal)));
  }

  async function getUnreleasedTracks(
    provider: string,
    externalId: string,
    request: UnreleasedTracksRequest,
    signal?: AbortSignal,
  ): Promise<UnreleasedTracksResponse> {
    const path = discoveryEntityPath('artists', provider, externalId, 'unreleased');
    const init = { ...signalInit(signal), timeoutMs: LONG_REQUEST_TIMEOUT_MS };
    return parseUnreleasedTracksResponse(
      await apiFetch(withQuery(path, unreleasedParams(request)), init),
    );
  }

  async function searchUnreleasedTracks(
    query: string,
    signal?: AbortSignal,
  ): Promise<UnreleasedSearchResponse> {
    const path = withQuery('/v1/discovery/unreleased/search', new URLSearchParams({ q: query }));
    return parseUnreleasedSearchResponse(await apiFetch(path, signalInit(signal)));
  }

  return {
    getAlbumTracks,
    getRelatedTracks,
    getEnrichment,
    getDeezerEnrichment,
    getArtistContent,
    getUnreleasedTracks,
    searchUnreleasedTracks,
  };
}
