import { createContext } from 'react';
import type { ReactNode } from 'react';

import { darkTheme, themes, type ColorScheme, type Theme } from '@shared/ui/core/theme/theme';
import { useThemePreference } from '@shared/ui/view/theme/ThemePreferenceProvider';

export const ThemeContext = createContext<Theme>(darkTheme);

interface ThemeProviderProps {
  scheme?: ColorScheme;
  children: ReactNode;
}

export function ThemeProvider({ scheme, children }: ThemeProviderProps) {
  const preferred = useThemePreference((s) => s.scheme);
  return (
    <ThemeContext.Provider value={themes[scheme ?? preferred]}>{children}</ThemeContext.Provider>
  );
}
