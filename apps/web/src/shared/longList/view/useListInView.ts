import type { ListInView } from '@shared/longList/core/drawnParts';
import type { RefObject } from 'react';
import { useCallback, useLayoutEffect, useMemo, useRef, useSyncExternalStore } from 'react';

const FIRST_GUESS_PX = 48;
const SCROLL_STEP_PX = 100;

interface Sizes {
  readonly heights: Map<string, number>;
  typical: number;
  gap: number;
}

interface TrackedList {
  readonly list: RefObject<HTMLUListElement>;
  readonly inView: Omit<ListInView, 'tabStops'>;
}

function idOf(row: Element | null): string | undefined {
  return row instanceof HTMLElement ? row.dataset.rowId : undefined;
}

function measure(list: HTMLElement, sizes: Sizes): void {
  const isFirst = sizes.heights.size === 0;
  for (const row of list.children) {
    const id = idOf(row);
    const { top, height } = row.getBoundingClientRect();
    if (id === undefined || height === 0) continue;
    sizes.heights.set(id, height);
    const above = row.previousElementSibling;
    if (above !== null && idOf(above) !== undefined) {
      sizes.gap = top - above.getBoundingClientRect().bottom;
    }
  }
  const measured = [...sizes.heights.values()];
  if (isFirst && measured.length > 0) {
    sizes.typical = measured.reduce((sum, height) => sum + height, 0) / measured.length;
  }
}

function rowWithFocus(list: HTMLElement, places: ReadonlyMap<string, number>): number | null {
  let row = Array.from(list.children).find((each) => each.contains(document.activeElement)) ?? null;
  while (row !== null) {
    const place = places.get(idOf(row) ?? '');
    if (place !== undefined) return place;
    row = row.nextElementSibling;
  }
  return null;
}

export function useListInView(
  scroller: RefObject<HTMLElement>,
  ids: readonly string[],
): TrackedList {
  const list = useRef<HTMLUListElement>(null);
  const sizes = useRef<Sizes>({ heights: new Map(), typical: FIRST_GUESS_PX, gap: 0 }).current;
  const places = useMemo(() => new Map(ids.map((id, index) => [id, index])), [ids]);

  const subscribe = useCallback(
    (changed: () => void) => {
      const box = scroller.current;
      box?.addEventListener('scroll', changed, { passive: true });
      box?.addEventListener('focusin', changed);
      addEventListener('resize', changed);
      return () => {
        box?.removeEventListener('scroll', changed);
        box?.removeEventListener('focusin', changed);
        removeEventListener('resize', changed);
      };
    },
    [scroller],
  );
  const seenHeight = useSyncExternalStore(subscribe, () => scroller.current?.clientHeight ?? 0);
  const from = useSyncExternalStore(subscribe, () => {
    if (scroller.current === null || list.current === null) return 0;
    const hidden =
      scroller.current.getBoundingClientRect().top - list.current.getBoundingClientRect().top;
    return Math.floor(hidden / SCROLL_STEP_PX) * SCROLL_STEP_PX;
  });
  const focused = useSyncExternalStore(subscribe, () =>
    list.current === null ? null : rowWithFocus(list.current, places),
  );

  useLayoutEffect(() => {
    if (list.current !== null) measure(list.current, sizes);
  });

  const heights = ids.map((id) => sizes.heights.get(id) ?? sizes.typical);
  const to = from + seenHeight + SCROLL_STEP_PX;
  return { list, inView: { heights, gap: sizes.gap, from, to, focused } };
}
