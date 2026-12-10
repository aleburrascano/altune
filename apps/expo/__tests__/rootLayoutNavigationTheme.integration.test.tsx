import 'react-native-gesture-handler/jestSetup';
import { Text } from 'react-native';
import { act, renderRouter, screen } from 'expo-router/testing-library';
import { useTheme as useNavigationTheme } from 'expo-router';

import { themes } from '@shared/ui';

const THEME_URI = 'file:///document/preferences/theme.json';

function NavigationBackground() {
  return <Text testID="navigation-background">{useNavigationTheme().colors.background}</Text>;
}

describe('the root layout paints the navigation screens in the app canvas', () => {
  it('gives the navigation screens the saved scheme canvas, not the router default', async () => {
    require('expo-file-system').__fs.seedFile(THEME_URI, JSON.stringify('light'));
    const { default: RootLayout } = require('@/app/_layout');

    renderRouter({ _layout: RootLayout, '(auth)/index': NavigationBackground });
    await act(async () => undefined);

    const shown = await screen.findByTestId('navigation-background');
    expect(shown.props.children).toBe(themes.light.color.canvas);
  }, 60_000);
});
