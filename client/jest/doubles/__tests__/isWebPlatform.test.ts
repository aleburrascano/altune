import { setPlatformOS } from '@testing/setPlatformOS';
import { isWebPlatform } from '@shared/device';

describe('isWebPlatform double', () => {
  it('says native until a test picks the web platform', () => {
    expect(isWebPlatform()).toBe(false);
  });

  it('follows the platform a test sets, and is native again in the next test', () => {
    setPlatformOS('web');

    expect(isWebPlatform()).toBe(true);
  });

  it('starts every test on the platform the project runs on', () => {
    expect(isWebPlatform()).toBe(false);
  });
});
