export const color = {
  dark: {
    canvas: '#121214',
    surface1: '#1C1C20',
    surface2: '#232328',
    border: '#2A2A30',
    scrim: 'rgba(0,0,0,0.6)',
    textPrimary: '#F4F4F6',
    textSecondary: '#A6A6AE',
    textTertiary: '#8C8C96',
    accent: '#2D5BFF',
    accentPressed: '#244BD6',
    accentTint: 'rgba(45,91,255,0.25)',
    accentText: '#6B8FFF',
    onAccent: '#FFFFFF',
    warning: '#F5B544',
    danger: '#FF5A5F',
    success: '#3DD68C',
    heroGradientStart: '#2D5BFF',
    heroGradientEnd: '#5B82FF',
  },
  light: {
    canvas: '#FFFFFF',
    surface1: '#F4F4F7',
    surface2: '#FFFFFF',
    border: '#E2E2E8',
    scrim: 'rgba(0,0,0,0.4)',
    textPrimary: '#0B0B0F',
    textSecondary: '#5B5B66',
    textTertiary: '#9A9AA6',
    accent: '#2D5BFF',
    accentPressed: '#244BD6',
    accentTint: 'rgba(45,91,255,0.12)',
    accentText: '#2D5BFF',
    onAccent: '#FFFFFF',
    warning: '#C77F12',
    danger: '#D6333A',
    success: '#1FB873',
    heroGradientStart: '#2D5BFF',
    heroGradientEnd: '#5B82FF',
  },
} as const;

export const spacing = {
  none: 0,
  '2xs': 2,
  xs: 4,
  sm: 8,
  md: 12,
  lg: 16,
  xl: 20,
  '2xl': 24,
  '3xl': 32,
  '4xl': 40,
  '5xl': 48,
} as const;

export const radius = {
  sm: 8,
  md: 12,
  lg: 16,
  xl: 24,
  full: 999,
} as const;

export const size = {
  minInteractiveHeight: 48,
  touchTarget: 44,
  sheetTopRadius: 20,
  pillPaddingVertical: 10,
} as const;

export const borderWidth = {
  emphasis: 2,
} as const;

export const sheetGrabber = {
  width: 36,
  height: 4,
  borderRadius: 2,
} as const;

export const fontFamily = {
  displaySemiBold: 'PlusJakartaSans_700Bold',
  displayMedium: 'PlusJakartaSans_600SemiBold',
  bodyRegular: 'Inter_400Regular',
  bodyMedium: 'Inter_500Medium',
  bodySemiBold: 'Inter_600SemiBold',
} as const;

export const typography = {
  displayL: {
    fontFamily: 'PlusJakartaSans_700Bold',
    fontSize: 28,
    lineHeight: 34,
    letterSpacing: -0.5,
  },
  editorial: {
    fontFamily: 'PlusJakartaSans_700Bold',
    fontSize: 34,
    lineHeight: 38,
    letterSpacing: -1,
  },
  title: {
    fontFamily: 'PlusJakartaSans_600SemiBold',
    fontSize: 20,
    lineHeight: 26,
  },
  body: {
    fontFamily: 'Inter_400Regular',
    fontSize: 16,
    lineHeight: 22,
  },
  bodyStrong: {
    fontFamily: 'Inter_600SemiBold',
    fontSize: 16,
    lineHeight: 22,
  },
  label: {
    fontFamily: 'Inter_500Medium',
    fontSize: 14,
    lineHeight: 18,
  },
  caption: {
    fontFamily: 'Inter_500Medium',
    fontSize: 12,
    lineHeight: 16,
  },
  overline: {
    fontFamily: 'Inter_600SemiBold',
    fontSize: 10,
    lineHeight: 13,
    letterSpacing: 0.8,
  },
} as const;

export const opacity = {
  pressed: 0.6,
  pressedSubtle: 0.85,
  dimmed: 0.7,
  disabled: 0.5,
} as const;

export const zLayer = {
  searchField: 10,
  suggestions: 20,
} as const;

export const shadow = {
  cover: '0px 8px 24px rgba(0, 0, 0, 0.45)',
} as const;
