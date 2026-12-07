import { describe, expect, it } from 'vitest';
import { createThemeRoot } from '@shared/devicePrefs/adapters/browser/themeRoot';

describe('the theme on the page root', () => {
  it('sets data-theme for light and dark and removes it for the system theme', () => {
    const root = document.createElement('html');
    const theme = createThemeRoot(root);

    theme.show('dark');
    expect(root.dataset['theme']).toBe('dark');
    theme.show('light');
    expect(root.dataset['theme']).toBe('light');
    theme.show('system');
    expect(root.dataset['theme']).toBeUndefined();
  });
});
