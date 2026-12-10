import { color } from '@shared/ui/core/theme/tokens.generated';

export type ColorScheme = 'dark' | 'light';

export interface ThemeColors {
  canvas: string;
  surface1: string;
  surface2: string;
  border: string;
  scrim: string;
  textPrimary: string;
  textSecondary: string;
  textTertiary: string;
  accent: string;
  accentPressed: string;
  accentTint: string;
  accentText: string;
  onAccent: string;
  warning: string;
  danger: string;
  success: string;
  heroGradient: readonly [string, string];
}

export interface Theme {
  scheme: ColorScheme;
  color: ThemeColors;
}

type SchemeTokens = (typeof color)[ColorScheme];

function themeOf(scheme: ColorScheme, tokens: SchemeTokens): Theme {
  const { heroGradientStart, heroGradientEnd, ...rest } = tokens;
  return { scheme, color: { ...rest, heroGradient: [heroGradientStart, heroGradientEnd] } };
}

export const darkTheme: Theme = themeOf('dark', color.dark);

const lightTheme: Theme = themeOf('light', color.light);

export const themes: Record<ColorScheme, Theme> = {
  dark: darkTheme,
  light: lightTheme,
};
