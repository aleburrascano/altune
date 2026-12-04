import { render } from '@testing-library/react-native';
import { Text } from 'react-native';
import { renderRouter, screen } from 'expo-router/testing-library';

import { ThemePreferenceProvider, ThemeProvider, createThemePreference } from '@shared/ui';
import { secureStoreDouble } from '@testing/fakes/secureStoreDouble';
import { createMemoryFileStore } from '@testing/fakes/files/inMemoryFileStore';

import { RootLayout } from '@/mobile';
import { StagingBanner } from '@/mobile/view/StagingBanner';
import { publicEnv } from '@/mobile/wiring/publicEnv';

const STAGING_URL = 'https://staging.altune.app';
const LEGACY_STAGING_URL = 'https://ijyjoyxhwmbmriwzazbx.supabase.co';
const PROD_URL = 'https://ellvexundmgvbbfqbzau.supabase.co';
const STORED_SESSION_KEY = 'sb-fixture-auth-token';
const EXPIRED_SESSION = {
  access_token: 'old',
  refresh_token: 'old-refresh',
  token_type: 'bearer',
  expires_in: 3600,
  expires_at: 1,
  user: { id: 'aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa', aud: 'authenticated' },
};
const BANNER_TEXT = 'Staging. Everything here is wiped every night. Use altune.duckdns.org.';

const { __http } = require('@testing/doubles/fetch.js');

function ignoreWarning(): void {}

function renderBannerBuiltFor(supabaseUrl: string | undefined) {
  const preference = createThemePreference({
    files: createMemoryFileStore(),
    log: { warn: ignoreWarning },
  });
  return render(
    <ThemePreferenceProvider store={preference}>
      <ThemeProvider>
        <StagingBanner supabaseUrl={supabaseUrl} />
      </ThemeProvider>
    </ThemePreferenceProvider>,
  );
}

describe('StagingBanner', () => {
  it('tells the person this is staging and wiped nightly on the staging build', () => {
    const { getByText } = renderBannerBuiltFor(STAGING_URL);

    expect(getByText(BANNER_TEXT)).toBeTruthy();
  });

  it('still marks a build that signs in through the old Supabase staging project', () => {
    const { getByText } = renderBannerBuiltFor(LEGACY_STAGING_URL);

    expect(getByText(BANNER_TEXT)).toBeTruthy();
  });

  it('renders nothing on the prod build', () => {
    const { queryByText } = renderBannerBuiltFor(PROD_URL);

    expect(queryByText(BANNER_TEXT)).toBeNull();
  });

  it('renders nothing on the prod web host or a lookalike of the staging host', () => {
    const prod = renderBannerBuiltFor('https://altune.app');
    const lookalike = renderBannerBuiltFor('https://staging.altune.app.example.com');

    expect(prod.queryByText(BANNER_TEXT)).toBeNull();
    expect(lookalike.queryByText(BANNER_TEXT)).toBeNull();
  });

  it('renders nothing on a Supabase URL that is not a URL', () => {
    const { queryByText } = renderBannerBuiltFor('not a url');

    expect(queryByText(BANNER_TEXT)).toBeNull();
  });

  it('renders nothing on a build that sets no Supabase URL at all', () => {
    const { queryByText } = renderBannerBuiltFor(undefined);

    expect(queryByText(BANNER_TEXT)).toBeNull();
  });
});

describe('the root layout on the staging build', () => {
  const originalUrl = publicEnv(process.env.EXPO_PUBLIC_SUPABASE_URL);

  afterEach(() => {
    if (originalUrl === undefined) delete process.env.EXPO_PUBLIC_SUPABASE_URL;
    else process.env.EXPO_PUBLIC_SUPABASE_URL = originalUrl;
  });

  it('shows the banner above the auth gate even while the gate shows a screen of its own', async () => {
    process.env.EXPO_PUBLIC_SUPABASE_URL = STAGING_URL;
    secureStoreDouble.seed(STORED_SESSION_KEY, JSON.stringify(EXPIRED_SESSION));
    __http.hang('POST /auth/v1/token');
    renderRouter({ _layout: RootLayout, index: () => <Text>home</Text> }, { initialUrl: '/' });

    expect(await screen.findByTestId('auth-splash')).toBeTruthy();
    expect(screen.getByText(BANNER_TEXT)).toBeTruthy();
    const tree = JSON.stringify(screen.toJSON());
    expect(tree.indexOf(BANNER_TEXT)).toBeLessThan(tree.indexOf('auth-splash'));
  });
});
