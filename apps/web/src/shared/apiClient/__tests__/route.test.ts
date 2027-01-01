import { route } from '@shared/apiClient';
import { describe, expect, it } from 'vitest';

describe('route', () => {
  it('returns a path with no parameters unchanged', () => {
    expect(route('/v1/tracks')).toBe('/v1/tracks');
  });

  it('fills each parameter and escapes it', () => {
    expect(route('/v1/tracks/{trackId}/retry', { trackId: 'a b/c' })).toBe(
      '/v1/tracks/a%20b%2Fc/retry',
    );
    expect(route('/v1/search/artists/{channel}/unreleased', { channel: 'UC?x' })).toBe(
      '/v1/search/artists/UC%3Fx/unreleased',
    );
  });
});
