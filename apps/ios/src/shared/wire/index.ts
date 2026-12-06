import type { components } from '@shared/wire/core/wire.generated';

export type { Loose, Optional, Override, Present } from '@shared/wire/core/derive';
export type {
  components as WireComponents,
  paths as WirePaths,
} from '@shared/wire/core/wire.generated';

export type WireSchemas = components['schemas'];
