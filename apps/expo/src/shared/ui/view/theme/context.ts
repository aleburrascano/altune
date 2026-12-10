import { createContext } from 'react';

import { darkTheme, type Theme } from '@shared/ui/core/theme/theme';

export const ThemeContext = createContext<Theme>(darkTheme);
