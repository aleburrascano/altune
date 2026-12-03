import React from 'react';
import { act, render, screen, fireEvent } from '@testing-library/react-native';

import { useThemePreference } from '@shared/ui';
import { stateOf } from '@testing/nodeProps';
import { AppearanceCard } from '@features/settings/view/AppearanceCard';

describe('AppearanceCard', () => {
  afterEach(() => {
    act(() => {
      useThemePreference.setState({ scheme: 'dark' });
    });
  });

  it('shows the dark segment selected with no ADR-0008 caveat', () => {
    useThemePreference.setState({ scheme: 'dark' });
    render(<AppearanceCard />);

    expect(stateOf(screen.getByTestId('settings-theme-dark')).selected).toBe(true);
    expect(stateOf(screen.getByTestId('settings-theme-light')).selected).toBe(false);
    expect(screen.queryByText('Light mode has no design pass yet (ADR-0008)')).toBeNull();
  });

  it('shows the light-mode caveat and selects the light segment on press', () => {
    render(<AppearanceCard />);

    fireEvent.press(screen.getByTestId('settings-theme-light'));

    expect(screen.getByText('Light mode has no design pass yet (ADR-0008)')).toBeTruthy();
    expect(stateOf(screen.getByTestId('settings-theme-light')).selected).toBe(true);
  });
});
