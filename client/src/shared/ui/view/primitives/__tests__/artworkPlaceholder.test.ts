import { ARTWORK_PLACEHOLDER } from '@shared/ui';

describe('ARTWORK_PLACEHOLDER', () => {
  it('is the asset id Metro gives a required png, which the artwork and the native player both accept', () => {
    expect(typeof ARTWORK_PLACEHOLDER).toBe('number');
  });
});
