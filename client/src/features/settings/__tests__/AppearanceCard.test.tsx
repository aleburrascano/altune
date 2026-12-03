import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react-native';

import { ThemePreferenceProvider, createThemePreference } from '@shared/ui';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';
import { stateOf } from '@testing/nodeProps';
import { AppearanceCard } from '@features/settings/view/AppearanceCard';

function ignoreWarning(): void {}

function renderCard() {
  const store = createThemePreference({
    files: createMemoryFileStore(),
    log: { warn: ignoreWarning },
  });
  render(
    <ThemePreferenceProvider store={store}>
      <AppearanceCard />
    </ThemePreferenceProvider>,
  );
}

describe('AppearanceCard', () => {
  it('shows the dark segment selected with no ADR-0008 caveat', () => {
    renderCard();

    expect(stateOf(screen.getByTestId('settings-theme-dark')).selected).toBe(true);
    expect(stateOf(screen.getByTestId('settings-theme-light')).selected).toBe(false);
    expect(screen.queryByText('Light mode has no design pass yet (ADR-0008)')).toBeNull();
  });

  it('shows the light-mode caveat and selects the light segment on press', () => {
    renderCard();

    fireEvent.press(screen.getByTestId('settings-theme-light'));

    expect(screen.getByText('Light mode has no design pass yet (ADR-0008)')).toBeTruthy();
    expect(stateOf(screen.getByTestId('settings-theme-light')).selected).toBe(true);
  });
});
