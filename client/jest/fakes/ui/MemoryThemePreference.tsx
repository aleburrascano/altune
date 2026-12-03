import React, { useState } from 'react';

import { ThemePreferenceProvider, createThemePreference } from '@shared/ui';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';

function ignoreWarning(): void {}

export function MemoryThemePreference({ children }: { children: React.ReactNode }) {
  const [store] = useState(() =>
    createThemePreference({ files: createMemoryFileStore(), log: { warn: ignoreWarning } }),
  );
  return <ThemePreferenceProvider store={store}>{children}</ThemePreferenceProvider>;
}
