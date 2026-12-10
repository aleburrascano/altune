import type { ReactNode } from 'react';

import { themes, type ColorScheme } from '@shared/ui/core/theme/theme';
import { ThemeContext } from '@shared/ui/view/theme/context';
import { useThemePreference } from '@shared/ui/view/theme/PreferenceProvider';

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
