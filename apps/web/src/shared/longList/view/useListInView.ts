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

function topsOf(ids: readonly string[], heights: readonly number[], gap: number) {
  const tops = new Map<string, number>();
  let top = 0;
  ids.forEach((id, index) => {
    tops.set(id, top);
    top += (heights[index] ?? 0) + gap;
  });
  return tops;
}

function rowOnScreen(box: Element, list: Element, isListed: (id: string) => boolean) {
  const screen = box.getBoundingClientRect();
  return Array.from(list.children).find((row) => {
    const { top, bottom } = row.getBoundingClientRect();
    return isListed(idOf(row) ?? '') && bottom > screen.top && top < screen.bottom;
  });
}

function hiddenAbove(box: Element, list: Element, tops: ReadonlyMap<string, number>): number {
  const row = rowOnScreen(box, list, (id) => tops.has(id)) ?? list;
  const place = tops.get(idOf(row) ?? '') ?? 0;
  return place + box.getBoundingClientRect().top - row.getBoundingClientRect().top;
}

function measureUnanchored(list: HTMLElement, sizes: Sizes): void {
  list.style.setProperty('overflow-anchor', 'none');
  measure(list, sizes);
  list.style.removeProperty('overflow-anchor');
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
  const landedOnStrip = useRef(false);
  const sizes = useRef<Sizes>({ heights: new Map(), typical: FIRST_GUESS_PX, gap: 0 }).current;
  const places = useMemo(() => new Map(ids.map((id, index) => [id, index])), [ids]);

  const subscribe = useCallback(
    (changed: () => void) => {
      const box = scroller.current;
      function scrolled(): void {
        if (box !== null && list.current !== null) {
          landedOnStrip.current = !rowOnScreen(box, list.current, (id) => id !== '');
        }
        changed();
      }
      box?.addEventListener('scroll', scrolled, { passive: true });
      box?.addEventListener('focusin', changed);
      addEventListener('resize', changed);
      return () => {
        box?.removeEventListener('scroll', scrolled);
        box?.removeEventListener('focusin', changed);
        removeEventListener('resize', changed);
      };
    },
    [scroller],
  );
  const heights = ids.map((id) => sizes.heights.get(id) ?? sizes.typical);
  const tops = topsOf(ids, heights, sizes.gap);
  const seenHeight = useSyncExternalStore(subscribe, () => scroller.current?.clientHeight ?? 0);
  const from = useSyncExternalStore(subscribe, () => {
    if (scroller.current === null || list.current === null) return 0;
    const hidden = hiddenAbove(scroller.current, list.current, tops);
    return Math.floor(hidden / SCROLL_STEP_PX) * SCROLL_STEP_PX;
  });
  const focused = useSyncExternalStore(subscribe, () =>
    list.current === null ? null : rowWithFocus(list.current, places),
  );

  useLayoutEffect(() => {
    if (list.current === null) return;
    if (landedOnStrip.current) measureUnanchored(list.current, sizes);
    else measure(list.current, sizes);
    landedOnStrip.current = false;
  });

  const to = from + seenHeight + SCROLL_STEP_PX;
  return { list, inView: { heights, gap: sizes.gap, from, to, focused } };
}
