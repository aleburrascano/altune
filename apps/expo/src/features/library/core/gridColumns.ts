import {
  TABLET_LAYOUT_MIN_WIDTH as TABLET_MIN_WIDTH,
  WIDE_LAYOUT_MIN_WIDTH as WIDE_MIN_WIDTH,
} from '@shared/ui';

const WIDE_CONTENT_5COL_MIN_WIDTH = 900;
const COVER_COLUMNS_WIDE = 4;
const COVER_COLUMNS_TABLET = 3;
const COVER_COLUMNS_PHONE = 2;
const COVER_COLUMNS_WIDE_CONTENT = 5;
const AVATAR_COLUMNS_WIDE = 6;
const AVATAR_COLUMNS_TABLET = 5;
const AVATAR_COLUMNS_PHONE = 3;
const PADDED_SIDES = 2;

interface CellSizeInput {
  width: number;
  columns: number;
  horizontalPadding: number;
  gap: number;
}

export function coverColumns(width: number): number {
  if (width >= WIDE_MIN_WIDTH) return COVER_COLUMNS_WIDE;
  if (width >= TABLET_MIN_WIDTH) return COVER_COLUMNS_TABLET;
  return COVER_COLUMNS_PHONE;
}

export function wideCoverColumns(width: number): number {
  if (width >= WIDE_CONTENT_5COL_MIN_WIDTH) return COVER_COLUMNS_WIDE_CONTENT;
  return coverColumns(width);
}

export function avatarColumns(width: number): number {
  if (width >= WIDE_MIN_WIDTH) return AVATAR_COLUMNS_WIDE;
  if (width >= TABLET_MIN_WIDTH) return AVATAR_COLUMNS_TABLET;
  return AVATAR_COLUMNS_PHONE;
}

export function cellSize(input: CellSizeInput): number {
  const available =
    input.width - input.horizontalPadding * PADDED_SIDES - input.gap * (input.columns - 1);
  return Math.floor(available / input.columns);
}
