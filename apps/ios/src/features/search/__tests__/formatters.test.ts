import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import {
  albumYear,
  formatRuntime,
  trackSubtitleWithFeaturing,
} from '@features/search/core/formatters';

function album(extras: Record<string, unknown>): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'album',
    title: 'Album',
    subtitle: 'Artist',
    image_url: null,
    confidence: 'high',
    sources: [],
    extras,
  });
}

const NEGATIVE_SECONDS = -5;
const HALF_MINUTE_SECONDS = 30;
const TWO_MINUTES_FIVE_SECONDS = 125;
const HOUR_AND_MINUTE_SECONDS = 3_660;
const EXACT_HOUR_SECONDS = 3_600;

describe('formatRuntime', () => {
  it('returns null at and below zero seconds', () => {
    expect(formatRuntime(0)).toBeNull();
    expect(formatRuntime(NEGATIVE_SECONDS)).toBeNull();
  });

  it('labels a sub-minute nonzero runtime distinctly from no data', () => {
    expect(formatRuntime(HALF_MINUTE_SECONDS)).toBe('< 1 min');
    expect(formatRuntime(HALF_MINUTE_SECONDS)).not.toBe(formatRuntime(0));
  });

  it('reports whole minutes for a sub-hour runtime', () => {
    expect(formatRuntime(TWO_MINUTES_FIVE_SECONDS)).toBe('2 min');
  });

  it('reports hours and minutes past the hour boundary', () => {
    expect(formatRuntime(HOUR_AND_MINUTE_SECONDS)).toBe('1 hr 1 min');
  });

  it('drops the minute remainder to zero at an exact hour', () => {
    expect(formatRuntime(EXACT_HOUR_SECONDS)).toBe('1 hr 0 min');
  });
});

describe('albumYear', () => {
  it('takes the four-digit year from the release date when present', () => {
    expect(albumYear(album({ release_date: '1994-11-01' }))).toBe('1994');
  });

  it('falls back to the year field when no release date exists', () => {
    expect(albumYear(album({ year: 1994 }))).toBe('1994');
  });

  it('falls back to the year field when the release date is an empty string', () => {
    expect(albumYear(album({ release_date: '', year: 1994 }))).toBe('1994');
  });

  it('returns null when neither release date nor year exists', () => {
    expect(albumYear(album({}))).toBeNull();
  });
});

describe('trackSubtitleWithFeaturing', () => {
  function track(title: string, subtitle: string): DiscoveryResult {
    return { ...album({}), kind: 'track', title, subtitle };
  }

  it('shows Soft Cell alone, with no phantom featured Cell appended', () => {
    expect(trackSubtitleWithFeaturing(track('Tainted Love', 'Soft Cell'))).toBe('Soft Cell');
  });

  it('shows a plain with in the title as no featured artist', () => {
    expect(trackSubtitleWithFeaturing(track('Dance with Me', 'Artist'))).toBe('Artist');
  });

  it('appends a real feat. credit to the subtitle', () => {
    expect(trackSubtitleWithFeaturing(track('Song (feat. Guest)', 'Artist'))).toBe('Artist, Guest');
  });
});
