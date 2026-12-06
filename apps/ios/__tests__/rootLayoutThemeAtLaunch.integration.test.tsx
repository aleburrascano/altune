import 'react-native-gesture-handler/jestSetup';
import { act, renderRouter, screen } from 'expo-router/testing-library';

import { transientRetryOptions } from '@testing/transientRetryOptions';
import { SettingsScreenWithAccount } from '@testing/fakes/mobile/SettingsScreenWithAccount';
import { stateOf } from '@testing/nodeProps';

const THEME_URI = 'file:///document/preferences/theme.json';

function RouteChild() {
  return <SettingsScreenWithAccount retryOptions={transientRetryOptions} />;
}

describe('the root layout reads the saved theme from the device file store at launch', () => {
  it('shows the light segment selected when the device holds a saved light scheme', async () => {
    require('expo-file-system').__fs.seedFile(THEME_URI, JSON.stringify('light'));
    const { default: RootLayout } = require('@/app/_layout');

    renderRouter({ _layout: RootLayout, '(auth)/index': RouteChild });
    await act(async () => undefined);

    const light = await screen.findByTestId('settings-theme-light');
    expect(stateOf(light).selected).toBe(true);
  }, 60_000);
});
