import { screenViewRoute } from '@/mobile/wiring/screenViewRoute';

describe('screenViewRoute', () => {
  it('keeps reporting the reset-password screen as /reset-password after it moved into the (auth) group', () => {
    expect(screenViewRoute(['(auth)', 'reset-password'])).toBe('/reset-password');
  });

  it('leaves every other route as its segments, groups included', () => {
    expect(screenViewRoute(['(tabs)', 'home'])).toBe('/(tabs)/home');
    expect(screenViewRoute(['(auth)', 'sign-in'])).toBe('/(auth)/sign-in');
  });
});
