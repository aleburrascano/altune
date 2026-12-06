import { navigateToProvider } from '@shared/auth/adapters/http/providerRedirect';

describe('navigateToProvider on native', () => {
  it('refuses a full-page redirect, which only web can make', () => {
    expect(() => navigateToProvider('https://accounts.example.test/o')).toThrow(
      'only possible on web',
    );
  });
});
