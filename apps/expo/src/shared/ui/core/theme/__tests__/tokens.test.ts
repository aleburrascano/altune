import { darkTheme, themes } from '@shared/ui/core/theme/theme';
import {
  borderWidth,
  fontFamily,
  minInteractiveHeight,
  opacity,
  radius,
  shadow,
  sheetGrabber,
  spacing,
  touchTarget,
  typography,
  zLayer,
} from '@shared/ui/core/theme/tokens';

describe('the generated tokens keep the values the app had before they were generated', () => {
  it('keeps the dark theme colors', () => {
    expect(darkTheme.color).toEqual({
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
      heroGradient: ['#2D5BFF', '#5B82FF'],
    });
  });

  it('keeps the light theme colors', () => {
    expect(themes.light.color).toEqual({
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
      danger: '#CC2F36',
      success: '#0C7A4B',
      heroGradient: ['#2D5BFF', '#5B82FF'],
    });
  });

  it('keeps the scales, type and effects', () => {
    expect(spacing).toEqual({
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
    });
    expect(radius).toEqual({ sm: 8, md: 12, lg: 16, xl: 24, full: 999 });
    expect(fontFamily.displayMedium).toBe('PlusJakartaSans_600SemiBold');
    expect(typography.editorial).toEqual({
      fontFamily: 'PlusJakartaSans_700Bold',
      fontSize: 34,
      lineHeight: 38,
      letterSpacing: -1,
    });
    expect(typography.title).toEqual({
      fontFamily: 'PlusJakartaSans_600SemiBold',
      fontSize: 20,
      lineHeight: 26,
    });
    expect({ minInteractiveHeight, touchTarget }).toEqual({
      minInteractiveHeight: 48,
      touchTarget: 44,
    });
    expect(borderWidth).toEqual({ emphasis: 2 });
    expect(opacity).toEqual({ pressed: 0.6, pressedSubtle: 0.85, dimmed: 0.7, disabled: 0.5 });
    expect(sheetGrabber).toEqual({ width: 36, height: 4, borderRadius: 2 });
    expect(zLayer).toEqual({ searchField: 10, suggestions: 20 });
    expect(shadow.cover).toBe('0px 8px 24px rgba(0, 0, 0, 0.45)');
  });
});
