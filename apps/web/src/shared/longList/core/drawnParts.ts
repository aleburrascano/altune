const MARGIN_PX = 1600;

export interface ListInView {
  readonly heights: readonly number[];
  readonly gap: number;
  readonly from: number;
  readonly to: number;
  readonly tabStops: readonly number[];
  readonly focused: number | null;
}

export type DrawnPart =
  | { readonly kind: 'row'; readonly index: number }
  | { readonly kind: 'skipped'; readonly after: number; readonly height: number };

interface Span {
  readonly first: number;
  readonly last: number;
}

function heightOf(heights: readonly number[], gap: number): number {
  return heights.reduce((sum, height) => sum + height + gap, -gap);
}

function nearView({ heights, gap, from, to }: ListInView): Span {
  const top = Math.min(from, heightOf(heights, gap) - (to - from)) - MARGIN_PX;
  const bottom = to + MARGIN_PX;
  let first = 0;
  let last = 0;
  let rowTop = 0;
  heights.forEach((height, index) => {
    if (rowTop + height <= top) first = index + 1;
    if (rowTop < bottom) last = index;
    rowTop += height + gap;
  });
  return { first: Math.min(first, last), last };
}

function stopsAround(tabStops: readonly number[], { first, last }: Span): (number | undefined)[] {
  return [tabStops.filter((stop) => stop < first).at(-1), tabStops.find((stop) => stop > last)];
}

function drawnRows(list: ListInView): readonly number[] {
  const { heights, tabStops, focused } = list;
  const span = nearView(list);
  const kept = new Set([tabStops.at(0), tabStops.at(-1), ...stopsAround(tabStops, span)]);
  if (focused !== null) {
    kept.add(focused).add(focused + 1);
    for (const stop of stopsAround(tabStops, { first: focused, last: focused })) kept.add(stop);
  }
  return heights
    .map((_, index) => index)
    .filter((index) => (index >= span.first && index <= span.last) || kept.has(index));
}

export function drawnParts(list: ListInView): readonly DrawnPart[] {
  const { heights, gap } = list;
  const parts: DrawnPart[] = [];
  let next = 0;
  function skipTo(index: number): void {
    if (index > next) {
      const height = heightOf(heights.slice(next, index), gap);
      parts.push({ kind: 'skipped', after: next - 1, height });
    }
    next = index + 1;
  }
  for (const index of drawnRows(list)) {
    skipTo(index);
    parts.push({ kind: 'row', index });
  }
  skipTo(heights.length);
  return parts;
}
