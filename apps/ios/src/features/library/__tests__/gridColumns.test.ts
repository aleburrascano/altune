import {
  avatarColumns,
  cellSize,
  coverColumns,
  wideCoverColumns,
} from '@features/library/core/gridColumns';

const TABLET_BREAKPOINT = 700;
const WIDE_BREAKPOINT = 1000;
const WIDE_CONTENT_BREAKPOINT = 900;
const BELOW_TABLET = TABLET_BREAKPOINT - 1;
const BELOW_WIDE = WIDE_BREAKPOINT - 1;
const BELOW_WIDE_CONTENT = WIDE_CONTENT_BREAKPOINT - 1;
const VERY_WIDE_WINDOW = 2000;
const NATIVE_LAPTOP_WINDOW = 1366;
const WIDE_WEB_WINDOW = 1440;

const TWO_COLUMNS = 2;
const THREE_COLUMNS = 3;
const FOUR_COLUMNS = 4;
const FIVE_COLUMNS = 5;
const SIX_COLUMNS = 6;

const CELL_PADDING = 10;
const CELL_GAP = 20;
const CELL_WIDTH_DIVIDES_CLEANLY = 300;
const CELL_WIDTH_WITH_REMAINDER = 301;
const CELL_WIDTH_ONE_COLUMN = 200;
const CELL_WIDTH_THREE_COLUMNS = 320;
const EVEN_CELL_SIZE = 130;
const ONE_COLUMN_CELL_SIZE = 180;
const THREE_COLUMN_CELL_SIZE = 86;

describe('coverColumns — breakpoints at 700 and 1000, inclusive lower bounds', () => {
  it('is 2 below the tablet breakpoint', () => {
    expect(coverColumns(0)).toBe(TWO_COLUMNS);
    expect(coverColumns(BELOW_TABLET)).toBe(TWO_COLUMNS);
  });

  it('turns to 3 exactly at the tablet breakpoint of 700', () => {
    expect(coverColumns(TABLET_BREAKPOINT)).toBe(THREE_COLUMNS);
    expect(coverColumns(BELOW_WIDE)).toBe(THREE_COLUMNS);
  });

  it('turns to 4 exactly at the wide breakpoint of 1000', () => {
    expect(coverColumns(WIDE_BREAKPOINT)).toBe(FOUR_COLUMNS);
    expect(coverColumns(VERY_WIDE_WINDOW)).toBe(FOUR_COLUMNS);
  });
});

describe('avatarColumns — same breakpoints, denser 3/5/6 ladder', () => {
  it('is 3 below the tablet breakpoint', () => {
    expect(avatarColumns(BELOW_TABLET)).toBe(THREE_COLUMNS);
  });

  it('turns to 5 exactly at 700 and holds until the wide breakpoint', () => {
    expect(avatarColumns(TABLET_BREAKPOINT)).toBe(FIVE_COLUMNS);
    expect(avatarColumns(BELOW_WIDE)).toBe(FIVE_COLUMNS);
  });

  it('turns to 6 exactly at 1000', () => {
    expect(avatarColumns(WIDE_BREAKPOINT)).toBe(SIX_COLUMNS);
  });
});

describe('cellSize — floor of the width left after padding and inter-cell gaps', () => {
  it('divides the remaining width evenly when it divides cleanly', () => {
    expect(
      cellSize({
        width: CELL_WIDTH_DIVIDES_CLEANLY,
        columns: TWO_COLUMNS,
        horizontalPadding: CELL_PADDING,
        gap: CELL_GAP,
      }),
    ).toBe(EVEN_CELL_SIZE);
  });

  it('floors a non-integer cell rather than rounding or returning a fraction', () => {
    expect(
      cellSize({
        width: CELL_WIDTH_WITH_REMAINDER,
        columns: TWO_COLUMNS,
        horizontalPadding: CELL_PADDING,
        gap: CELL_GAP,
      }),
    ).toBe(EVEN_CELL_SIZE);
  });

  it('subtracts the gap only between cells, so one column subtracts no gap', () => {
    expect(
      cellSize({
        width: CELL_WIDTH_ONE_COLUMN,
        columns: 1,
        horizontalPadding: CELL_PADDING,
        gap: CELL_GAP,
      }),
    ).toBe(ONE_COLUMN_CELL_SIZE);
  });

  it('subtracts one fewer gap than columns for a three-column grid', () => {
    expect(
      cellSize({
        width: CELL_WIDTH_THREE_COLUMNS,
        columns: THREE_COLUMNS,
        horizontalPadding: CELL_PADDING,
        gap: CELL_GAP,
      }),
    ).toBe(THREE_COLUMN_CELL_SIZE);
  });
});

describe('coverColumns — holds at 4 past 1000, native has no tier at 1400', () => {
  it('stays at 4 for a native window of 1366pt', () => {
    expect(coverColumns(NATIVE_LAPTOP_WINDOW)).toBe(FOUR_COLUMNS);
  });

  it('stays at 4 for a native window of 1440pt', () => {
    expect(coverColumns(WIDE_WEB_WINDOW)).toBe(FOUR_COLUMNS);
  });
});

describe('wideCoverColumns — coverColumns tiers plus a 5-column tier at 900 content width', () => {
  it('matches coverColumns below the 900 content-width tier', () => {
    expect(wideCoverColumns(BELOW_TABLET)).toBe(coverColumns(BELOW_TABLET));
    expect(wideCoverColumns(BELOW_WIDE_CONTENT)).toBe(coverColumns(BELOW_WIDE_CONTENT));
  });

  it('turns to 5 exactly at the 900 content-width tier', () => {
    expect(wideCoverColumns(WIDE_CONTENT_BREAKPOINT)).toBe(FIVE_COLUMNS);
  });

  it('gives at least 5 columns at a 1440 wide-web content width', () => {
    expect(wideCoverColumns(WIDE_WEB_WINDOW)).toBe(FIVE_COLUMNS);
  });
});
