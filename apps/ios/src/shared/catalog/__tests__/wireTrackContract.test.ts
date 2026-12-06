import { parseTrackResponse } from '@shared/apiClient';
import type { WireComponents } from '@shared/wire';
import { asTrackId, toPlaybackTrack } from '@shared/catalog';
import { trackResponseFactory } from '@testing/factories';

const wireTrack: WireComponents['schemas']['TrackDTO'] = trackResponseFactory.build({
  id: asTrackId('0a0b0c0d-0000-4000-8000-000000000001'),
  title: 'Song',
  artist: 'Artist',
  album: 'Album',
  duration_seconds: 215.5,
  added_at: '2026-01-01T00:00:00Z',
  acquisition_status: 'pending',
  failure_reason: null,
  artwork_url: 'https://example.com/art.jpg',
  featured_artists: [{ name: 'Guest', mbid: null, deezer_id: null }],
});

describe('a track from go-api becomes a playable track', () => {
  it('carries everything the player reads from the wire track', () => {
    const track = parseTrackResponse(wireTrack);

    const playable = toPlaybackTrack(track);

    expect(playable.source).toEqual({ kind: 'library', trackId: track.id });
    expect(playable.title).toBe(track.title);
    expect(playable.artist).toBe(track.artist);
    expect(playable.artworkUrl).toBe(track.artwork_url);
    expect(typeof playable.durationSeconds).toBe('number');
    expect(playable.featuredArtists?.[0]?.name).toBe('Guest');
  });
});
