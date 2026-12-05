import type { FavoriteKey } from '@shared/catalog/core/ids';

export const DISCOVERY_KINDS = ['artist', 'album', 'track'] as const;
export const DISCOVERY_CONFIDENCES = ['high', 'medium', 'low'] as const;
export const PROVIDER_STATUSES = [
  'ok',
  'timeout',
  'error',
  'rate_limited',
  'circuit_open',
  'pending',
] as const;

export type DiscoveryKind = (typeof DISCOVERY_KINDS)[number];
export type DiscoveryConfidence = (typeof DISCOVERY_CONFIDENCES)[number];
export type DiscoveryProviderStatus = (typeof PROVIDER_STATUSES)[number];

export interface DiscoverySource {
  readonly provider: string;
  readonly external_id: string;
  readonly url: string;
}

export interface DiscoveryResult {
  readonly kind: DiscoveryKind;
  readonly title: string;
  readonly subtitle: string | null;
  readonly image_url: string | null;
  readonly confidence: DiscoveryConfidence;
  readonly result_signature?: string | undefined;
  readonly favorite_key?: FavoriteKey | undefined;
  readonly identity_key?: string | undefined;
  readonly sources: readonly DiscoverySource[];
  readonly extras: Record<string, unknown>;
}

export interface DiscoveryProviderInfo {
  readonly provider: string;
  readonly status: DiscoveryProviderStatus;
  readonly result_count: number;
  readonly latency_ms: number;
}

export interface RelatedGroup {
  readonly relationship: string;
  readonly related_to: string;
  readonly items: readonly DiscoveryResult[];
}

export interface ResultSection {
  readonly kind: DiscoveryKind;
  readonly items: readonly DiscoveryResult[];
  readonly has_more: boolean;
}

export interface DiscoverySearchResponse {
  readonly query: string;
  readonly query_norm: string;
  readonly search_id?: string | undefined;
  readonly results: readonly DiscoveryResult[];
  readonly top_result?: DiscoveryResult | undefined;
  readonly sections: readonly ResultSection[];
  readonly providers: readonly DiscoveryProviderInfo[];
  readonly partial: boolean;
  readonly cache: { readonly hit: boolean; readonly fetched_at: string | null };
  readonly corrected_query?: string;
  readonly original_query?: string;
  readonly related?: readonly RelatedGroup[];
  readonly total: number;
  readonly offset: number;
  readonly has_more: boolean;
}

export interface DiscoverySuggestion {
  readonly text: string;
  readonly kind: string;
  readonly popularity: number;
}

export interface DiscoverySuggestResponse {
  readonly suggestions: readonly DiscoverySuggestion[];
}

export interface SearchHistoryItem {
  readonly query: string;
  readonly query_norm: string;
  readonly executed_at: string;
}

export interface DiscoverySearchHistoryResponse {
  readonly items: readonly SearchHistoryItem[];
  readonly total: number;
}
