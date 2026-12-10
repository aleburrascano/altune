import { partialOf } from '@testing/typedDoubles';
import type {
  DeezerEnrichmentResponse as WireDeezerEnrichment,
  ListAlbumsResponse as WireAlbumsPage,
  UnreleasedTracksResponse as WireUnreleasedTracks,
} from '@shared/apiClient';
import {
  toAlbumsPage,
  toDeezerEnrichment,
  toUnreleasedTracks,
} from '@features/search/adapters/http/detailMapping';

const AUDIO_LINK = { provider: 'yt', external_id: 'abc', url: 'https://example.com/a' };

const WIRE_UNRELEASED: WireUnreleasedTracks = {
  pending: true,
  items: [
    {
      key: 'k1',
      identity_key: 'leak|artist',
      genius_id: 7,
      tracker_key: null,
      title: 'Leak',
      quality: 'CDQ',
      quality_rank: 2,
      cover_url: null,
      genius_url: null,
      release_date: '2026-01-01',
      has_media: true,
      off_streaming: true,
      audio_links: [AUDIO_LINK],
      open_url: 'https://example.com/open',
      open_host: 'example.com',
      best_version_title: 'Leak (v2)',
      extras: { source: 'tracker' },
      versions: [
        {
          title: 'Leak (v2)',
          label: 'v2',
          quality: 'HQ',
          audio_links: [AUDIO_LINK],
          open_url: null,
          open_host: null,
          extras: {},
        },
      ],
    },
  ],
};

describe('toUnreleasedTracks', () => {
  it('copies every field of a track and of each version into the core type', () => {
    const mapped = toUnreleasedTracks(WIRE_UNRELEASED);

    expect(mapped).toEqual(WIRE_UNRELEASED);
  });

  it('gives back new objects, so a change to the wire value cannot reach the core value', () => {
    const mapped = toUnreleasedTracks(WIRE_UNRELEASED);

    expect(mapped.items[0]).not.toBe(WIRE_UNRELEASED.items[0]);
    expect(mapped.items[0]?.versions[0]).not.toBe(WIRE_UNRELEASED.items[0]?.versions[0]);
    expect(mapped.items[0]?.audio_links[0]).not.toBe(AUDIO_LINK);
  });

  it('drops a field the core type does not name', () => {
    const wire = { ...WIRE_UNRELEASED, items: [{ ...WIRE_UNRELEASED.items[0], stray: 1 }] };

    expect(toUnreleasedTracks(partialOf<WireUnreleasedTracks>(wire)).items[0]).not.toHaveProperty(
      'stray',
    );
  });
});

describe('toAlbumsPage', () => {
  it('keeps the total and the six fields of each album group, and drops the rest', () => {
    const wire: WireAlbumsPage = {
      total: 9,
      items: [
        {
          key: 'radiohead|ok computer',
          identity_key: 'ok computer|radiohead',
          most_recent_added_at: '2026-01-01T00:00:00Z',
          album: 'OK Computer',
          artist: 'Radiohead',
          artwork_url: null,
          year: 1997,
          track_count: 12,
        },
      ],
    };

    expect(toAlbumsPage(wire)).toEqual({
      total: 9,
      items: [
        {
          identity_key: 'ok computer|radiohead',
          album: 'OK Computer',
          artist: 'Radiohead',
          artwork_url: null,
          year: 1997,
          track_count: 12,
        },
      ],
    });
  });
});

describe('toDeezerEnrichment', () => {
  const base: WireDeezerEnrichment = {
    has_content: true,
    bpm: 120,
    gain: -9.5,
    explicit: false,
    label: 'Parlophone',
    genres: ['rock'],
    upc: '123',
    record_type: 'album',
  };

  it('leaves featured_artists off when the wire has none', () => {
    expect(toDeezerEnrichment(base)).not.toHaveProperty('featured_artists');
  });

  it('carries featured_artists when the wire has them', () => {
    const featured = [{ name: 'Guest', id: '1' }];
    const mapped = toDeezerEnrichment(
      partialOf<WireDeezerEnrichment>({ ...base, featured_artists: featured }),
    );

    expect(mapped.featured_artists).toEqual(featured);
  });
});
