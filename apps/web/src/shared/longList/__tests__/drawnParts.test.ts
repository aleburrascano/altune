import type { DrawnPart, ListInView } from '@shared/longList/core/drawnParts';
import { drawnParts } from '@shared/longList/core/drawnParts';
import fc from 'fast-check';
import { describe, expect, it } from 'vitest';

const THREE = 3;
const HUNDRED = 100;
const THOUSAND = 1000;
const MOST_ROWS = 300;
const MOST_ALWAYS_DRAWN = 8;
const ROW_PX = 40;
const GAP_PX = 10;
const MARGIN_PX = 1600;

function rows(count: number, height = ROW_PX): number[] {
  return Array.from({ length: count }, () => height);
}

function listOf(changes: Partial<ListInView>): ListInView {
  return {
    heights: rows(THOUSAND),
    gap: GAP_PX,
    from: 0,
    to: 800,
    tabStops: [],
    focused: null,
    ...changes,
  };
}

function drawn(parts: readonly DrawnPart[]): number[] {
  return parts.filter((part) => part.kind === 'row').map((part) => part.index);
}

function spans(parts: readonly DrawnPart[]): string {
  const shown = drawn(parts);
  const firsts = shown.filter((index) => !shown.includes(index - 1));
  const lasts = shown.filter((index) => !shown.includes(index + 1));
  return firsts
    .map((first, at) =>
      first === lasts[at] ? String(first) : `${String(first)}-${String(lasts[at])}`,
    )
    .join(' ');
}

function stops(indexes: string): number[] {
  return indexes.split(' ').map(Number);
}

const anyList = fc
  .array(fc.record({ height: fc.integer({ min: 20, max: 200 }), stops: fc.boolean() }), {
    minLength: 1,
    maxLength: MOST_ROWS,
  })
  .chain((all) =>
    fc.record({
      heights: fc.constant(all.map(({ height }) => height)),
      gap: fc.integer({ min: 0, max: 30 }),
      from: fc.integer({ min: -200, max: 30_000 }),
      seen: fc.integer({ min: 100, max: 1500 }),
      tabStops: fc.constant(
        all.map(({ stops }, index) => (stops ? index : null)).filter((index) => index !== null),
      ),
      focused: fc.option(fc.nat({ max: all.length - 1 })),
    }),
  )
  .map(({ seen, ...list }): ListInView => ({ ...list, to: list.from + seen }));

describe('the parts of a long list that are drawn', () => {
  it('draws every row of a short list, and no empty strip', () => {
    expect(drawnParts(listOf({ heights: rows(THREE) }))).toEqual([
      { kind: 'row', index: 0 },
      { kind: 'row', index: 1 },
      { kind: 'row', index: 2 },
    ]);
  });

  it('draws nothing for an empty list', () => {
    expect(drawnParts(listOf({ heights: [] }))).toEqual([]);
  });

  it('draws the rows within 1600 px of what is seen, and a strip as tall as the rows it skips', () => {
    const parts = drawnParts(listOf({ from: 20_000, to: 20_800 }));

    expect(spans(parts)).toBe('368-447');
    expect(parts.at(0)).toEqual({ kind: 'skipped', after: -1, height: 18_390 });
    expect(parts.at(-1)).toEqual({ kind: 'skipped', after: 447, height: 27_590 });
  });

  it('counts a tall row in the strip with its own height', () => {
    const heights = rows(THOUSAND);
    heights[HUNDRED] = 120;

    const parts = drawnParts(listOf({ heights, from: 20_000, to: 20_800 }));

    expect(spans(parts)).toBe('366-446');
    expect(parts.at(0)).toEqual({ kind: 'skipped', after: -1, height: 18_370 });
  });

  it('draws the end of the list when it became shorter than the place that was seen', () => {
    const parts = drawnParts(listOf({ heights: rows(HUNDRED), from: 40_000, to: 40_800 }));

    expect(spans(parts)).toBe('52-99');
  });

  it('keeps the first, the last and the nearest row with controls, so Tab can reach them', () => {
    const parts = drawnParts(
      listOf({ from: 20_000, to: 20_800, tabStops: stops('5 90 300 400 500 700 900') }),
    );

    expect(spans(parts)).toBe('5 300 368-447 500 900');
  });

  it('keeps the row that has the focus, the one after it, and the rows Tab goes to from there', () => {
    const parts = drawnParts(
      listOf({ from: 20_000, to: 20_800, tabStops: stops('5 90 100 120 900'), focused: 100 }),
    );

    expect(spans(parts)).toBe('5 90 100-101 120 368-447 900');
  });

  it('is as tall as the whole list, whatever is skipped', () => {
    fc.assert(
      fc.property(anyList, (list) => {
        const { heights, gap } = list;
        const parts = drawnParts(list);
        const height = parts.reduce(
          (sum, part) => sum + (part.kind === 'row' ? (heights[part.index] ?? 0) : part.height),
          gap * (parts.length - 1),
        );

        expect(height).toBe(heights.reduce((sum, each) => sum + each + gap, -gap));
      }),
    );
  });

  it('draws every row that is seen, in order and once', () => {
    fc.assert(
      fc.property(anyList, (list) => {
        const { heights, gap } = list;
        const shown = drawn(drawnParts(list));
        const tops = heights.map((_, index) =>
          heights.slice(0, index).reduce((sum, each) => sum + each + gap, 0),
        );
        const seen = tops
          .map((top, index) => ({ index, top, bottom: top + (heights[index] ?? 0) }))
          .filter(({ top, bottom }) => bottom > list.from && top < list.to)
          .map(({ index }) => index);

        expect(shown).toEqual([...new Set(shown)].sort((left, right) => left - right));
        expect(shown).toEqual(expect.arrayContaining(seen));
      }),
    );
  });

  it('draws no more rows than fit near the view, and a few that must stay', () => {
    fc.assert(
      fc.property(anyList, (list) => {
        const shortest = Math.min(...list.heights) + list.gap;
        const near = (list.to - list.from + MARGIN_PX + MARGIN_PX) / shortest;

        expect(drawn(drawnParts(list)).length).toBeLessThanOrEqual(
          Math.ceil(near) + 1 + MOST_ALWAYS_DRAWN,
        );
      }),
    );
  });
});
