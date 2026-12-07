import type { ThemeSink } from '@shared/devicePrefs/ports/devicePorts';

export function createThemeRoot(root: HTMLElement): ThemeSink {
  return {
    show(theme) {
      if (theme === 'system') delete root.dataset['theme'];
      else root.dataset['theme'] = theme;
    },
  };
}
