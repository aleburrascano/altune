import {
  DISCOVERY_CONFIDENCES,
  DISCOVERY_KINDS,
  PROVIDER_STATUSES,
  asFavoriteKey,
  type FavoriteKey,
  type DiscoveryKind,
  type DiscoveryProviderInfo,
  type DiscoveryResult,
  type DiscoverySearchHistoryResponse,
  type DiscoverySearchResponse,
  type DiscoverySource,
  type DiscoverySuggestResponse,
  type DiscoverySuggestion,
  type RelatedGroup,
  type ResultSection,
  type SearchHistoryItem,
} from '@shared/catalog';
import { clampLimit } from '@shared/apiClient/core/endpointLimits';
import {
  emptyKeyReporter,
  type EmptyKeyReporter,
} from '@shared/apiClient/adapters/emptyFavoriteKey';
import { signalInit, withQuery, type ApiClient } from '@shared/apiClient/adapters/http';
import {
  parseArray,
  parseListEnvelope,
  asBoolean,
  asNumber,
  asRecord,
  asString,
  conformsTo,
  member,
  nullableString,
  type OpenEnum,
} from '@shared/apiClient/core/wireDecoders';
import type { components } from '@shared/apiClient/core/wire.generated';

type Schemas = components['schemas'];

type OpenSource = OpenEnum<Schemas['SourceRefDTO'], 'provider'>;

const asWireSource = conformsTo<OpenSource>();
const asWireSuggestion = conformsTo<OpenEnum<Schemas['SuggestionDTO'], 'kind'>>();
const asWireHistoryItem = conformsTo<Schemas['SearchHistoryItemDTO']>();
const asWireHistoryRequest = conformsTo<Schemas['RecordSearchHistoryRequest']>();
const asWireProvider = conformsTo<OpenEnum<Schemas['ProviderStatusDTO'], 'provider'>>();
const asWireCache = conformsTo<Schemas['CacheDTO']>();
const asWireSection = conformsTo<Omit<Schemas['ResultSectionDTO'], 'items'>>();
const asWireRelated =
  conformsTo<Omit<OpenEnum<Schemas['RelatedGroupDTO'], 'relationship'>, 'items'>>();
const asWireResult = conformsTo<
  Pick<Schemas['SearchResultDTO'], 'kind' | 'title' | 'confidence'> & {
    readonly sources: readonly OpenSource[];
  }
>();

function parseDiscoverySource(value: unknown, at: string): DiscoverySource {
  const r = asRecord(value, at);
  return asWireSource({
    provider: asString(r.provider, `${at}.provider`),
    external_id: asString(r.external_id, `${at}.external_id`),
    url: asString(r.url, `${at}.url`),
  });
}

function isMember<T extends string>(text: string, allowed: readonly T[]): text is T {
  return allowed.some((candidate) => candidate === text);
}

function parseDiscoveryResult(
  value: unknown,
  at: string,
  reportEmptyKey: EmptyKeyReporter,
): DiscoveryResult {
  const r = asRecord(value, at);
  if (r.favorite_key === '') reportEmptyKey(`${at}.favorite_key`);
  const kind = member(r.kind, DISCOVERY_KINDS, `${at}.kind`);
  const confidence = member(r.confidence, DISCOVERY_CONFIDENCES, `${at}.confidence`);
  return {
    ...asWireResult({
      kind,
      title: asString(r.title, `${at}.title`),
      confidence,
      sources: parseArray(r.sources, `${at}.sources`, parseDiscoverySource),
    }),
    subtitle: nullableString(r.subtitle, `${at}.subtitle`),
    image_url: nullableString(r.image_url, `${at}.image_url`),
    extras: asRecord(r.extras, `${at}.extras`),
    ...optionalResultSignature(r, at),
    ...identityKeyField(r, at),
    ...optionalFavoriteKey(r, at),
  };
}

interface ResultSignatureField {
  result_signature?: string;
}

interface IdentityKeyField {
  identity_key?: string;
}

function identityKeyField(r: Record<string, unknown>, at: string): IdentityKeyField {
  if (r.identity_key == null && r.kind !== 'track') return {};
  return { identity_key: asString(r.identity_key, `${at}.identity_key`) };
}

interface FavoriteKeyField {
  favorite_key?: FavoriteKey;
}

function optionalResultSignature(r: Record<string, unknown>, at: string): ResultSignatureField {
  if (r.result_signature == null) return {};
  return { result_signature: asString(r.result_signature, `${at}.result_signature`) };
}

function optionalFavoriteKey(r: Record<string, unknown>, at: string): FavoriteKeyField {
  if (r.favorite_key == null || r.favorite_key === '') return {};
  return { favorite_key: asFavoriteKey(asString(r.favorite_key, `${at}.favorite_key`)) };
}

function parseSearchResult(
  value: unknown,
  at: string,
  reportEmptyKey: EmptyKeyReporter,
): DiscoveryResult | null {
  const r = asRecord(value, at);
  if (!isMember(asString(r.kind, `${at}.kind`), DISCOVERY_KINDS)) return null;
  const confidence = asString(r.confidence, `${at}.confidence`);
  const known = isMember(confidence, DISCOVERY_CONFIDENCES) ? confidence : 'low';
  return parseDiscoveryResult({ ...r, confidence: known }, at, reportEmptyKey);
}

export function parseResultArray(value: unknown, at: string): DiscoveryResult[] {
  const reportEmptyKey = emptyKeyReporter();
  return parseArray(value, at, (item, itemAt) =>
    parseSearchResult(item, itemAt, reportEmptyKey),
  ).filter((item) => item !== null);
}

function parseProvider(value: unknown, at: string): DiscoveryProviderInfo {
  const r = asRecord(value, at);
  const status = asString(r.status, `${at}.status`);
  return asWireProvider({
    provider: asString(r.provider, `${at}.provider`),
    status: isMember(status, PROVIDER_STATUSES) ? status : 'error',
    result_count: asNumber(r.result_count, `${at}.result_count`),
    latency_ms: asNumber(r.latency_ms, `${at}.latency_ms`),
  });
}

function parseSection(value: unknown, at: string): ResultSection | null {
  const r = asRecord(value, at);
  const kind = asString(r.kind, `${at}.kind`);
  if (!isMember(kind, DISCOVERY_KINDS)) return null;
  return {
    ...asWireSection({ kind, has_more: asBoolean(r.has_more, `${at}.has_more`) }),
    items: parseResultArray(r.items, `${at}.items`),
  };
}

function parseRelated(value: unknown, at: string): RelatedGroup {
  const r = asRecord(value, at);
  return {
    ...asWireRelated({
      relationship: asString(r.relationship, `${at}.relationship`),
      related_to: asString(r.related_to, `${at}.related_to`),
    }),
    items: parseResultArray(r.items, `${at}.items`),
  };
}

interface CacheInfo {
  hit: boolean;
  fetched_at: string | null;
}

function parseCache(value: unknown, at: string): CacheInfo {
  const r = asRecord(value, at);
  return asWireCache({
    hit: asBoolean(r.hit, `${at}.hit`),
    fetched_at: nullableString(r.fetched_at, `${at}.fetched_at`),
  });
}

interface TopResultField {
  top_result?: DiscoveryResult;
}

function topResult(parsed: DiscoveryResult | null): TopResultField {
  if (parsed === null) return {};
  return { top_result: parsed };
}

const SEARCH_AT = 'DiscoverySearchResponse';

type WireRecord = Record<string, unknown>;
type OptionalSearchText = 'search_id' | 'corrected_query' | 'original_query';
type SearchPaging = Pick<DiscoverySearchResponse, 'total' | 'offset' | 'has_more'>;
type SearchBody = SearchPaging & Pick<DiscoverySearchResponse, 'results' | 'sections'>;
type OptionalTopResult = Pick<DiscoverySearchResponse, 'top_result'>;
type OptionalRelated = Pick<DiscoverySearchResponse, 'related'>;

function searchHeader(r: WireRecord): Omit<DiscoverySearchResponse, keyof SearchBody> {
  return {
    query: asString(r.query, `${SEARCH_AT}.query`),
    query_norm: asString(r.query_norm, `${SEARCH_AT}.query_norm`),
    providers: parseArray(r.providers, `${SEARCH_AT}.providers`, parseProvider),
    partial: asBoolean(r.partial, `${SEARCH_AT}.partial`),
    cache: parseCache(r.cache, `${SEARCH_AT}.cache`),
  };
}

function searchSections(r: WireRecord): ResultSection[] {
  if (r.sections == null) return [];
  return parseArray(r.sections, `${SEARCH_AT}.sections`, parseSection).filter((s) => s !== null);
}

function searchResults(r: WireRecord): DiscoveryResult[] {
  if (r.results == null) return [];
  return parseResultArray(r.results, `${SEARCH_AT}.results`);
}

function searchPaging(r: WireRecord, resultCount: number): SearchPaging {
  return {
    total: r.total == null ? resultCount : asNumber(r.total, `${SEARCH_AT}.total`),
    offset: r.offset == null ? 0 : asNumber(r.offset, `${SEARCH_AT}.offset`),
    has_more: r.has_more == null ? false : asBoolean(r.has_more, `${SEARCH_AT}.has_more`),
  };
}

function searchBody(r: WireRecord): SearchBody {
  const results = searchResults(r);
  return { results, sections: searchSections(r), ...searchPaging(r, results.length) };
}

function optionalText(
  r: WireRecord,
  key: OptionalSearchText,
): Partial<Record<OptionalSearchText, string>> {
  if (r[key] == null) return {};
  return { [key]: asString(r[key], `${SEARCH_AT}.${key}`) };
}

function optionalTopResult(r: WireRecord): OptionalTopResult {
  if (r.top_result == null) return {};
  return topResult(parseSearchResult(r.top_result, `${SEARCH_AT}.top_result`, emptyKeyReporter()));
}

function optionalRelated(r: WireRecord): OptionalRelated {
  if (r.related == null) return {};
  return { related: parseArray(r.related, `${SEARCH_AT}.related`, parseRelated) };
}

function searchExtras(r: WireRecord): Partial<DiscoverySearchResponse> {
  return {
    ...optionalText(r, 'search_id'),
    ...optionalTopResult(r),
    ...optionalText(r, 'corrected_query'),
    ...optionalText(r, 'original_query'),
    ...optionalRelated(r),
  };
}

function parseDiscoverySearchResponse(value: unknown): DiscoverySearchResponse {
  const r = asRecord(value, SEARCH_AT);
  return { ...searchBody(r), ...searchHeader(r), ...searchExtras(r) };
}

function parseSuggestion(value: unknown, at: string): DiscoverySuggestion {
  const r = asRecord(value, at);
  return asWireSuggestion({
    text: asString(r.text, `${at}.text`),
    kind: asString(r.kind, `${at}.kind`),
    popularity: asNumber(r.popularity, `${at}.popularity`),
  });
}

function parseDiscoverySuggestResponse(value: unknown): DiscoverySuggestResponse {
  const at = 'DiscoverySuggestResponse';
  const r = asRecord(value, at);
  return {
    suggestions: parseArray(r.suggestions, `${at}.suggestions`, parseSuggestion),
  };
}

function parseSearchHistoryItem(value: unknown, at: string): SearchHistoryItem {
  const r = asRecord(value, at);
  return asWireHistoryItem({
    query: asString(r.query, `${at}.query`),
    query_norm: asString(r.query_norm, `${at}.query_norm`),
    executed_at: asString(r.executed_at, `${at}.executed_at`),
  });
}

function parseDiscoverySearchHistoryResponse(value: unknown): DiscoverySearchHistoryResponse {
  const at = 'DiscoverySearchHistoryResponse';
  const r = asRecord(value, at);
  return parseListEnvelope(r, at, parseSearchHistoryItem);
}

interface SearchHistoryParams {
  limit?: number;
}

interface SearchDiscoveryParams {
  q: string;
  kinds?: readonly DiscoveryKind[];
  limit?: number;
  offset?: number;
  saveHistory?: boolean;
  searchId?: string;
}

interface SuggestDiscoveryParams {
  q: string;
  limit?: number;
}

export function createDiscoveryApi({ apiFetch, apiSend }: Pick<ApiClient, 'apiFetch' | 'apiSend'>) {
  async function searchDiscovery(
    params: SearchDiscoveryParams,
    signal?: AbortSignal,
  ): Promise<DiscoverySearchResponse> {
    const qs = new URLSearchParams({ q: params.q });
    if (params.kinds && params.kinds.length > 0) {
      qs.set('kinds', params.kinds.join(','));
    }
    if (params.limit !== undefined) {
      qs.set('limit', String(clampLimit('search', params.limit)));
    }
    if (params.offset !== undefined && params.offset > 0) {
      qs.set('offset', String(params.offset));
    }
    if (params.saveHistory === false) {
      qs.set('save_history', 'false');
    }
    if (params.searchId !== undefined) {
      qs.set('search_id', params.searchId);
    }
    const body = await apiFetch(withQuery('/v1/discovery/search', qs), signalInit(signal));
    return parseDiscoverySearchResponse(body);
  }

  async function suggestDiscovery(
    params: SuggestDiscoveryParams,
    signal?: AbortSignal,
  ): Promise<DiscoverySuggestResponse> {
    const qs = new URLSearchParams({ q: params.q });
    if (params.limit !== undefined) {
      qs.set('limit', String(clampLimit('suggest', params.limit)));
    }
    const body = await apiFetch(withQuery('/v1/discovery/suggest', qs), signalInit(signal));
    return parseDiscoverySuggestResponse(body);
  }

  async function listSearchHistory(
    params?: SearchHistoryParams,
    signal?: AbortSignal,
  ): Promise<DiscoverySearchHistoryResponse> {
    const qs = new URLSearchParams();
    if (params?.limit !== undefined) {
      qs.set('limit', String(clampLimit('search_history', params.limit)));
    }
    const body = await apiFetch(withQuery('/v1/discovery/search-history', qs), signalInit(signal));
    return parseDiscoverySearchHistoryResponse(body);
  }

  async function recordSearchHistory(query: string): Promise<void> {
    await apiSend('/v1/discovery/search-history', 'POST', asWireHistoryRequest({ query }));
  }

  async function clearSearchHistory(): Promise<void> {
    await apiFetch('/v1/discovery/search-history', { method: 'DELETE' });
  }

  return {
    searchDiscovery,
    suggestDiscovery,
    listSearchHistory,
    recordSearchHistory,
    clearSearchHistory,
  };
}
