import type { Hit, HitKind } from '@features/search/core/hit';

export interface HitSection {
  readonly kind: HitKind;
  readonly hasMore: boolean;
  readonly items: readonly Hit[];
}

export type ProviderStatus =
  | 'ok'
  | 'timeout'
  | 'error'
  | 'rate_limited'
  | 'circuit_open'
  | 'pending'
  | 'unknown';

export interface SearchProviderOutcome {
  readonly provider: string;
  readonly status: ProviderStatus;
}

export type RelationshipKind = 'library_matches' | 'album_tracks' | 'artist_albums' | 'other';

export interface RelatedGroup {
  readonly relationship: RelationshipKind;
  readonly relatedTo: string;
  readonly items: readonly Hit[];
}

export interface SearchPage {
  readonly related: readonly RelatedGroup[];
  readonly providers: readonly SearchProviderOutcome[];
  readonly query: string;
  readonly offset: number;
  readonly hasMore: boolean;
  readonly total: number;
  readonly partial: boolean;
  readonly searchId: string | null;
  readonly correctedQuery: string | null;
  readonly originalQuery: string | null;
  readonly topResult: Hit | null;
  readonly sections: readonly HitSection[];
  readonly results: readonly Hit[];
}
