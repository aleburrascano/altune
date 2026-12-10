import type { UnreleasedSearchHit } from '@shared/catalog';
import type { Override, WireSchemas } from '@shared/wire';

export type UnreleasedSearchResponse = Override<
  WireSchemas['UnreleasedSearchResponseDTO'],
  'items',
  readonly UnreleasedSearchHit[]
>;
