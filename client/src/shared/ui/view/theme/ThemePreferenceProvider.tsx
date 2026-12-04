import { createContext, use } from 'react';
import type { ReactNode } from 'react';
import { useStore } from 'zustand';

import type {
  ThemePreferenceState,
  ThemePreferenceStore,
} from '@shared/ui/view/theme/themePreference';

const ThemePreferenceContext = createContext<ThemePreferenceStore | null>(null);

interface ThemePreferenceProviderProps {
  store: ThemePreferenceStore;
  children: ReactNode;
}

export function ThemePreferenceProvider({ store, children }: ThemePreferenceProviderProps) {
  return (
    <ThemePreferenceContext.Provider value={store}>{children}</ThemePreferenceContext.Provider>
  );
}

export function useThemePreference<T>(select: (state: ThemePreferenceState) => T): T {
  const store = use(ThemePreferenceContext);
  if (store === null) {
    throw new Error('useThemePreference needs a ThemePreferenceProvider above it');
  }
  return useStore(store, select);
}
