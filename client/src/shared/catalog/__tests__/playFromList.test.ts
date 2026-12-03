import { type TrackResponse, asTrackId, buildPlayableQueue } from '@shared/catalog';
import { partialOf } from '@testing/typedDoubles';
import { trackResponseFactory } from '@testing/factories';

function trackResponse(overrides: Partial<TrackResponse> = {}): TrackResponse {
  const defaults = trackResponseFactory.build({
    id: asTrackId('track-1'),
    title: 'Title',
    artist: 'Artist',
    album: null,
    duration_seconds: 200,
    added_at: '2026-01-01T00:00:00Z',
    acquisition_status: 'ready',
    artwork_url: null,
    failure_reason: null,
    year: null,
    genre: null,
    track_number: null,
    album_artist: null,
    isrc: null,
    audio_ref: null,
  });
  return partialOf<TrackResponse>({ ...defaults, ...overrides });
}

describe('buildPlayableQueue', () => {
  it('filters out unplayable Tracks and keeps the rest in order', () => {
    const tracks = [
      trackResponse({ id: asTrackId('a'), acquisition_status: 'ready' }),
      trackResponse({ id: asTrackId('b'), acquisition_status: 'pending' }),
      trackResponse({ id: asTrackId('c'), acquisition_status: 'failed' }),
      trackResponse({ id: asTrackId('d'), acquisition_status: 'ready' }),
    ];

    const { playable } = buildPlayableQueue(tracks, asTrackId('a'));

    expect(playable.map((t) => t.source)).toEqual([
      { kind: 'library', trackId: 'a' },
      { kind: 'library', trackId: 'd' },
    ]);
  });

  it('finds the start index of the tapped Track within the filtered, playable list', () => {
    const tracks = [
      trackResponse({ id: asTrackId('a'), acquisition_status: 'pending' }),
      trackResponse({ id: asTrackId('b'), acquisition_status: 'ready' }),
      trackResponse({ id: asTrackId('c'), acquisition_status: 'ready' }),
    ];

    expect(buildPlayableQueue(tracks, asTrackId('c')).startIndex).toBe(1);
  });

  it('falls back to index 0 when the tapped Track became unacquirable between render and tap', () => {
    const tracks = [
      trackResponse({ id: asTrackId('a'), acquisition_status: 'ready' }),
      trackResponse({ id: asTrackId('b'), acquisition_status: 'ready' }),
    ];

    const { startIndex } = buildPlayableQueue(tracks, asTrackId('no-longer-ready'));

    expect(startIndex).toBe(0);
  });

  it('falls back to index 0 for a deliberately empty target id, as used for a shuffle-all action', () => {
    const tracks = [
      trackResponse({ id: asTrackId('a'), acquisition_status: 'ready' }),
      trackResponse({ id: asTrackId('b'), acquisition_status: 'ready' }),
    ];

    const { startIndex } = buildPlayableQueue(tracks, null);

    expect(startIndex).toBe(0);
  });

  it('returns an empty playable list when every Track is unacquirable', () => {
    const tracks = [
      trackResponse({ id: asTrackId('a'), acquisition_status: 'pending' }),
      trackResponse({ id: asTrackId('b'), acquisition_status: 'failed' }),
    ];

    const { playable, startIndex } = buildPlayableQueue(tracks, asTrackId('a'));

    expect(playable).toEqual([]);
    expect(startIndex).toBe(0);
  });

  it('returns an empty playable list for an empty Track list', () => {
    const { playable, startIndex } = buildPlayableQueue([], asTrackId('anything'));

    expect(playable).toEqual([]);
    expect(startIndex).toBe(0);
  });
});
