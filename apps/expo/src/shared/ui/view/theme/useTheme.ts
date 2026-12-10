import { use } from 'react';

import type { Theme } from '@shared/ui/core/theme/theme';
import { ThemeContext } from '@shared/ui/view/theme/Provider';

export function useTheme(): Theme {
  return use(ThemeContext);
}
