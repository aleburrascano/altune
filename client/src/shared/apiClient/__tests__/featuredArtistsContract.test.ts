import { featuredArtistsFromExtras } from '@shared/catalog';
import { wireFixture } from '@testing/wireFixtures';

describe('featured artists in the Go extras map', () => {
  it('are read back with the name, mbid and deezer id the server sent', () => {
    const sent = wireFixture('featured_artist_extras') as Record<string, unknown>;

    const [artist] = featuredArtistsFromExtras([sent]);

    expect(artist).toMatchObject({ name: sent['name'], mbid: sent['mbid'] });
    expect(JSON.stringify(artist)).toContain(String(sent['deezer_id']));
  });
});
