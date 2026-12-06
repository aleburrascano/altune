import {
  type TrackResponse,
  asTrackId,
  type PlaybackTrack,
  trackKey,
  parseTrackKey,
  toPlaybackTrack,
} from '@shared/catalog';
import { partialOf } from '@testing/typedDoubles';
import { trackResponseFactory } from '@testing/factories';

function track(source: PlaybackTrack['source']): PlaybackTrack {
  return { source, title: 'Title', artist: 'Artist', artworkUrl: null };
}

describe('trackKey', () => {
  it('keys a library Track by its trackId', () => {
    expect(trackKey(track({ kind: 'library', trackId: asTrackId('abc-123') }))).toBe(
      'library:abc-123',
    );
  });

  it('keys a preview Track by its previewUrl', () => {
    expect(trackKey(track({ kind: 'preview', previewUrl: 'https://cdn.example.com/p.mp3' }))).toBe(
      'preview:https://cdn.example.com/p.mp3',
    );
  });

  it('never collides a library key with a preview key carrying the same identity string', () => {
    const libraryKey = trackKey(track({ kind: 'library', trackId: asTrackId('shared-id') }));
    const previewKey = trackKey(track({ kind: 'preview', previewUrl: 'shared-id' }));

    expect(libraryKey).not.toBe(previewKey);
  });
});

function trackResponse(overrides: Partial<TrackResponse> = {}): TrackResponse {
  const defaults = trackResponseFactory.build({
    id: asTrackId('track-1'),
    title: 'Title',
    artist: 'Artist',
    album: 'Album',
    duration_seconds: 210,
    added_at: '2026-01-01T00:00:00Z',
    acquisition_status: 'ready',
    artwork_url: 'https://cdn.example.com/art.jpg',
    failure_reason: null,
    year: 2020,
    genre: 'Rock',
    track_number: 3,
    album_artist: 'Album Artist',
    isrc: 'US1234567890',
    audio_ref: 'ref-1',
    featured_artists: [{ name: 'Featured', mbid: null, deezer_id: null }],
  });
  return partialOf<TrackResponse>({ ...defaults, ...overrides });
}

describe('parseTrackKey', () => {
  it('keeps a key built by trackKey for a library and a preview track', () => {
    const library = trackKey(track({ kind: 'library', trackId: asTrackId('t1') }));
    const preview = trackKey(track({ kind: 'preview', previewUrl: 'https://p/1.mp3' }));

    expect(parseTrackKey(library)).toBe('library:t1');
    expect(parseTrackKey(preview)).toBe('preview:https://p/1.mp3');
  });

  it.each(['', 't1', 'library:', 'preview:', 'other:t1', ' library:t1', true, null, undefined, {}])(
    'reads nothing from %p',
    (value) => {
      expect(parseTrackKey(value)).toBeNull();
    },
  );
});

describe('toPlaybackTrack', () => {
  it('maps a fully populated library Track into a playback Track', () => {
    expect(toPlaybackTrack(trackResponse())).toEqual({
      source: { kind: 'library', trackId: 'track-1' },
      title: 'Title',
      artist: 'Artist',
      artworkUrl: 'https://cdn.example.com/art.jpg',
      durationSeconds: 210,
      featuredArtists: [{ name: 'Featured', mbid: null, deezer_id: null }],
    });
  });

  it('falls back to null artwork when artwork_url is missing', () => {
    expect(toPlaybackTrack(trackResponse({ artwork_url: null })).artworkUrl).toBeNull();
  });

  it('falls back to undefined duration when duration_seconds is missing', () => {
    expect(
      toPlaybackTrack(trackResponse({ duration_seconds: null })).durationSeconds,
    ).toBeUndefined();
  });

  it('derives a library source keyed by the Track id', () => {
    expect(toPlaybackTrack(trackResponse({ id: asTrackId('track-42') })).source).toEqual({
      kind: 'library',
      trackId: 'track-42',
    });
  });
});
