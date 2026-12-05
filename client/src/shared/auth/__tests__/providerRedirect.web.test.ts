import { navigateToProvider } from '@shared/auth/adapters/http/providerRedirect.web';

describe('navigateToProvider on web', () => {
  it('sends the whole page to the provider', () => {
    const assigned: string[] = [];
    Object.defineProperty(window, 'location', {
      value: { assign: (url: string) => assigned.push(url) },
      configurable: true,
    });

    navigateToProvider('https://accounts.example.test/o');

    expect(assigned).toEqual(['https://accounts.example.test/o']);
  });
});
