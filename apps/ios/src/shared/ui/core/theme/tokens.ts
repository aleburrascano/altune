import { size, typography as generatedTypography } from '@shared/ui/core/theme/tokens.generated';

export {
  borderWidth,
  fontFamily,
  opacity,
  radius,
  shadow,
  sheetGrabber,
  spacing,
  zLayer,
} from '@shared/ui/core/theme/tokens.generated';

export type TypographyVariant = keyof typeof generatedTypography;

export interface TypographyStyle {
  fontFamily: string;
  fontSize: number;
  lineHeight: number;
  letterSpacing?: number;
}

export const typography: Record<TypographyVariant, TypographyStyle> = generatedTypography;

export const { minInteractiveHeight, touchTarget, sheetTopRadius, pillPaddingVertical } = size;

const TWO = 2;

export function halved(size: number) {
  return size / TWO;
}

export function doubled(size: number) {
  return size * TWO;
}
