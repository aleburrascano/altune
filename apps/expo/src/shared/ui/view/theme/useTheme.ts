import { use } from 'react';

import type { Theme } from '@shared/ui/core/theme/theme';
import { ThemeContext } from '@shared/ui/view/theme/context';

export function useTheme(): Theme {
  return use(ThemeContext);
}
