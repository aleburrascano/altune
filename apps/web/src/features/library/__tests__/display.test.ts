import { describe, expect, it } from 'vitest';
import {
  albumLine,
  playlistSummary,
  queueFrom,
  statusText,
  trackLine,
} from '@features/library/core/display';
import { albumOf, trackOf } from '@testing/libraryFakes';

const SECONDS_PER_HOUR = 3600;
const TEN_MINUTES = 600;
const TWO_TRACKS = 2;
const TWENTY_SECONDS = 20;

describe('library display', () => {
  it('words each acquisition status, reading an unknown one as in the library', () => {
    expect(statusText('pending')).toBe('Downloading…');
    expect(statusText('failed')).toBe('Download failed');
    expect(statusText('ready')).toBe('In library');
    expect(statusText('unknown')).toBe('In library');
  });

  it('describes a track by artist and album, and an album by artist, year and size', () => {
    expect(trackLine(trackOf())).toBe('Ada Artist · Dawn');
    expect(trackLine(trackOf({ album: null }))).toBe('Ada Artist');
    expect(albumLine(albumOf())).toBe('Ada Artist · 1999 · 3 tracks');
    expect(albumLine(albumOf({ year: null, trackCount: 1 }))).toBe('Ada Artist · 1 track');
  });

  it('plays only a track that has finished downloading', () => {
    expect(queueFrom([trackOf({ status: 'ready' })], 'track-1')).toEqual([
      {
        trackId: 'track-1',
        title: 'First Light',
        artist: 'Ada Artist',
        artworkUrl: null,
        durationSeconds: 215,
      },
    ]);
    expect(queueFrom([trackOf({ status: 'pending' })], 'track-1')).toEqual([]);
    expect(queueFrom([trackOf({ status: 'failed' })], 'track-1')).toEqual([]);
    expect(queueFrom([trackOf({ status: 'unknown' })], 'track-1')).toEqual([]);
  });

  it('queues from the chosen track to the end, in the server order, skipping unplayable ones', () => {
    const tracks = [
      trackOf({ id: 'a', title: 'A' }),
      trackOf({ id: 'b', title: 'B' }),
      trackOf({ id: 'c', title: 'C', status: 'pending' }),
      trackOf({ id: 'd', title: 'D' }),
    ];

    expect(queueFrom(tracks, 'b').map((track) => track.trackId)).toEqual(['b', 'd']);
    expect(queueFrom(tracks, 'a').map((track) => track.trackId)).toEqual(['a', 'b', 'd']);
  });

  it('summarises a playlist by count and rounded minutes, leaving out a length under half a minute', () => {
    expect(playlistSummary(TWO_TRACKS, TEN_MINUTES)).toBe('2 tracks · 10 min');
    expect(playlistSummary(1, SECONDS_PER_HOUR)).toBe('1 track · 60 min');
    expect(playlistSummary(1, TWENTY_SECONDS)).toBe('1 track');
    expect(playlistSummary(0, 0)).toBe('0 tracks');
  });
});
