import { render, screen } from '@testing-library/react-native';
import { propOf } from '@testing/nodeProps';

import type { PlaylistHeroData } from '@features/library/core/library/rows';
import { PlaylistHero } from '@features/library/view/playlist/Hero';

const playlist: PlaylistHeroData = {
  name: 'Late Night',
  trackCount: 12,
  previewArtworkUrls: [],
  totalDurationSeconds: undefined,
};

const TWELVE_TRACKS_PATTERN = /^12 tracks/;
const ONE_MINUTE_S = 60;
const HALF_MINUTE_S = 30;
const ONE_HOUR_S = 3600;
const TWO_HOURS_S = 7200;

function renderedMeta(totalDurationSeconds?: number): string {
  render(
    <PlaylistHero
      playlist={{ ...playlist, totalDurationSeconds }}
      isEditing={false}
      editName={playlist.name}
      onEditNameChange={jest.fn()}
      onStartEditing={jest.fn()}
      onConfirmRename={jest.fn()}
      onPlay={jest.fn()}
      onShuffle={jest.fn()}
      onAddTracks={jest.fn()}
    />,
  );
  const text = propOf(screen.getByText(TWELVE_TRACKS_PATTERN), 'children');
  if (typeof text !== 'string') throw new Error('the track count is not one text child');
  return text;
}

describe('playlist hero — a minutes remainder that rounds up to an hour carries', () => {
  it.each<[string, number, string]>([
    ['1h 59m 59s', TWO_HOURS_S - 1, '12 tracks · 2h 0m'],
    ['1h 59m 1s', TWO_HOURS_S - ONE_MINUTE_S + 1, '12 tracks · 2h 0m'],
    ['59m 59s', ONE_HOUR_S - 1, '12 tracks · 1h 0m'],
    ['59m 1s', ONE_HOUR_S - ONE_MINUTE_S + 1, '12 tracks · 1h 0m'],
  ])('carries the rounded-up minutes of %s into the hours', (_case, seconds, expected) => {
    expect(renderedMeta(seconds)).toBe(expected);
  });
});

describe('playlist hero — durations that need no carry keep their own minutes', () => {
  it.each<[number, string]>([
    [TWO_HOURS_S, '12 tracks · 2h 0m'],
    [ONE_HOUR_S, '12 tracks · 1h 0m'],
    [ONE_HOUR_S + ONE_MINUTE_S + 1, '12 tracks · 1h 2m'],
    [ONE_HOUR_S - ONE_MINUTE_S, '12 tracks · 59m'],
    [ONE_MINUTE_S + HALF_MINUTE_S, '12 tracks · 2m'],
    [1, '12 tracks · 1m'],
  ])('renders %i seconds as "%s"', (seconds, expected) => {
    expect(renderedMeta(seconds)).toBe(expected);
  });
});

describe('playlist hero — an unknown total duration leaves the track count alone', () => {
  it.each<[string, number | undefined]>([
    ['missing', undefined],
    ['zero', 0],
  ])('drops the separator when the total is %s', (_case, seconds) => {
    expect(renderedMeta(seconds)).toBe('12 tracks');
  });
});
