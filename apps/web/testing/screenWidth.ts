import type { MediaSource } from '@features/playback';

export const WIDE_PX = 1440;
export const DRAWER_PX = 1100;
export const PHONE_PX = 390;

export interface FakeMedia extends MediaSource {
  readonly setWidth: (widthPx: number) => void;
}

const WIDTH_QUERY = /\((min|max)-width: (\d+)px\)/;

function widthMatches(query: string, width: number): boolean {
  const found = WIDTH_QUERY.exec(query);
  if (found === null) return false;
  const limit = Number(found[2]);
  return found[1] === 'min' ? width >= limit : width <= limit;
}

export function fakeMedia(initialWidthPx: number): FakeMedia {
  let width = initialWidthPx;
  const listeners = new Map<string, Set<() => void>>();
  return {
    matches: (query) => widthMatches(query, width),
    subscribe: (query, listener) => {
      const set = listeners.get(query) ?? new Set<() => void>();
      set.add(listener);
      listeners.set(query, set);
      return () => {
        set.delete(listener);
      };
    },
    setWidth: (next) => {
      width = next;
      for (const set of listeners.values()) for (const listener of set) listener();
    },
  };
}
