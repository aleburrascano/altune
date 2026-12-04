export interface FavoriteLane {
  epoch: number;
  confirmed: boolean | undefined;
  desired: boolean;
  taps: number;
}

export type FavoriteLanes = Map<string, FavoriteLane>;

export function createFavoriteLanes(): FavoriteLanes {
  return new Map();
}
