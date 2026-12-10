import type { components, paths } from '@shared/wire/core/wire.generated';

export type { Loose, Optional, Override, Present } from '@shared/wire/core/derive';
export type {
  components as WireComponents,
  paths as WirePaths,
} from '@shared/wire/core/wire.generated';

export type WireSchemas = components['schemas'];

export type WireQuery<
  Path extends keyof paths,
  Method extends keyof paths[Path],
> = paths[Path][Method] extends { readonly parameters: { readonly query?: infer Query } }
  ? NonNullable<Query>
  : never;
