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
    expect(
      route('/v1/discovery/albums/{provider}/{externalId}/tracks', {
        provider: 'deezer',
        externalId: '42',
      }),
    ).toBe('/v1/discovery/albums/deezer/42/tracks');
  });
});
