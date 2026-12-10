import type { FavoriteKey } from '@shared/catalog/core/ids';
import type { Optional, Override, Present, WireSchemas } from '@shared/wire';

export type DiscoveryKind = Extract<WireSchemas['ResultKindName'], 'artist' | 'album' | 'track'>;
export type DiscoveryConfidence = WireSchemas['ConfidenceName'];
export type DiscoveryProviderStatus = WireSchemas['ProviderStatusName'];

export const DISCOVERY_KINDS = [
  'artist',
  'album',
  'track',
] as const satisfies readonly DiscoveryKind[];
export const DISCOVERY_CONFIDENCES = [
  'high',
  'medium',
  'low',
] as const satisfies readonly DiscoveryConfidence[];
export const PROVIDER_STATUSES = [
  'ok',
  'timeout',
  'error',
  'rate_limited',
  'circuit_open',
  'pending',
] as const satisfies readonly DiscoveryProviderStatus[];

export type DiscoverySource = Override<WireSchemas['SourceRefDTO'], 'provider', string>;

type ResultDto = WireSchemas['SearchResultDTO'];
type ResultWithKnownKind = Override<
  Override<ResultDto, 'kind', DiscoveryKind>,
  'confidence',
  DiscoveryConfidence
>;
type ResultWithPlainFields = Override<
  Override<
    Override<
      Present<ResultWithKnownKind, 'subtitle' | 'image_url'>,
      'subtitle' | 'image_url',
      string | null
    >,
    'sources',
    readonly DiscoverySource[]
  >,
  'extras',
  Record<string, unknown>
>;

export type DiscoveryResult = Optional<
  Override<ResultWithPlainFields, 'favorite_key', FavoriteKey>,
  'result_signature' | 'favorite_key' | 'identity_key'
>;

export type DiscoveryProviderInfo = Override<WireSchemas['ProviderStatusDTO'], 'provider', string>;

export type RelatedGroup = Override<
  Override<WireSchemas['RelatedGroupDTO'], 'relationship', string>,
  'items',
  readonly DiscoveryResult[]
>;

export type ResultSection = Override<
  Override<WireSchemas['ResultSectionDTO'], 'kind', DiscoveryKind>,
  'items',
  readonly DiscoveryResult[]
>;

type SearchResponseDto = WireSchemas['DiscoverySearchResponse'];
type SearchResponseWithResults = Override<
  Override<
    Override<SearchResponseDto, 'results', readonly DiscoveryResult[]>,
    'sections',
    readonly ResultSection[]
  >,
  'providers',
  readonly DiscoveryProviderInfo[]
>;

export type DiscoverySearchResponse = Optional<
  Override<
    Override<SearchResponseWithResults, 'top_result', DiscoveryResult>,
    'related',
    readonly RelatedGroup[]
  >,
  'search_id' | 'top_result'
>;

export type DiscoverySuggestion = Override<WireSchemas['SuggestionDTO'], 'kind', string>;

export type DiscoverySuggestResponse = Override<
  WireSchemas['SuggestResponse'],
  'suggestions',
  readonly DiscoverySuggestion[]
>;

export type SearchHistoryItem = WireSchemas['SearchHistoryItemDTO'];

export type DiscoverySearchHistoryResponse = WireSchemas['SearchHistoryResponse'];
