import type { UnreleasedSearchHit } from '@shared/catalog';

export interface UnreleasedSearchResponse {
  items: readonly UnreleasedSearchHit[];
}
