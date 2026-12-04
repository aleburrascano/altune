import { isPrerender } from '@shared/device';

function removeWindow(): void {
  Reflect.deleteProperty(globalThis, 'window');
}

beforeEach(removeWindow);
afterEach(removeWindow);

describe('isPrerender (web)', () => {
  it('is true where there is no window, as in the static export', () => {
    expect(isPrerender()).toBe(true);
  });

  it('is false in a browser', () => {
    Object.defineProperty(globalThis, 'window', { value: {}, configurable: true });
    expect(isPrerender()).toBe(false);
  });
});
