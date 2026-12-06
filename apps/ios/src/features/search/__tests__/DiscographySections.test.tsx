import { fireEvent, render, screen } from '@testing-library/react-native';
import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import { DiscographySections } from '@features/search/view/DiscographySections';

import { propOf, styleOf } from '@testing/nodeProps';
import { setPlatformOS } from '@testing/setPlatformOS';
import { WINDOW_WIDTH, setWindowWidth } from '@testing/setWindowWidth';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';

const ALBUM_CARD_TEST_ID = /^detail-album-\d+$/;
const DISCOGRAPHY_CHIP_TEST_ID = /^detail-discography-(album|single|ep)$/;
const RELEASE_CAP = 10;
const OVER_CAP_RELEASES = 12;
const SINGLES_TOTAL = 13;
const ALBUMS_TOTAL = 15;
const FEW_RELEASES = 2;
const THREE_RELEASES = 3;
const GRID_RELEASES = 8;
const PRESSABLE_RELEASES = 6;
const RAIL_CARD_WIDTH = 128;
const NARROW_GRID_WIDTH = 640;
const WIDE_GRID_WIDTH = 1200;
const TINY_GRID_WIDTH = 120;
const MEASURED_GRID_WIDTH = 800;
const MIN_COLUMNS = 4;
const TOO_MANY_COLUMNS = 7;

beforeEach(() => {
  recordLogs();
});

beforeEach(() => {
  setWindowWidth(WINDOW_WIDTH.phone);
});

function album(extras: Record<string, unknown>): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'album',
    title: 'Zero Tracks',
    subtitle: null,
    image_url: null,
    confidence: 'high',
    sources: [{ provider: 'test', external_id: 'ext-1', url: 'https://altune.test/a1' }],
    extras,
  });
}

function savedAlbum(title: string): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'album',
    title,
    subtitle: 'Prolific Artist',
    image_url: null,
    confidence: 'high',
    sources: [],
    extras: { record_type: 'album', track_count: 3 },
  });
}

describe('DiscographySections(): a track_count of 0 is announced exactly as it is shown', () => {
  it('shows "0 tracks" and announces it in the accessibility label', () => {
    render(
      <DiscographySections
        albums={[album({ record_type: 'album', track_count: 0 })]}
        onAlbumPress={jest.fn()}
      />,
    );

    expect(screen.getByText('0 tracks')).toBeTruthy();

    const label = propOf(screen.getByTestId('detail-album-0'), 'accessibilityLabel');
    expect(label).toContain('0 tracks');
  });
});

describe('DiscographySections(): "See all" on a discography longer than the rail window', () => {
  it('mounts a window of cards rather than one card per album', () => {
    const albums = Array.from({ length: 300 }, (_unused, i) => savedAlbum(`Album ${i}`));
    render(<DiscographySections albums={albums} onAlbumPress={jest.fn()} />);

    fireEvent.press(screen.getByTestId('detail-see-all-album'));

    const cards = screen.queryAllByTestId(ALBUM_CARD_TEST_ID);
    expect(cards.length).toBeGreaterThan(0);
    expect(cards.length).toBeLessThanOrEqual(RELEASE_CAP);
  });
});

function release(title: string, recordType: string): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'album',
    title,
    subtitle: null,
    image_url: null,
    confidence: 'high',
    sources: [],
    extras: { record_type: recordType, track_count: 1 },
  });
}

function releases(count: number, recordType: string, prefix: string): DiscoveryResult[] {
  return Array.from({ length: count }, (_unused, i) => release(`${prefix} ${i}`, recordType));
}

describe('DiscographySections(): which record-type chips show', () => {
  it('renders nothing for an empty discography or one with no known record type', () => {
    const empty = render(<DiscographySections albums={[]} onAlbumPress={jest.fn()} />);
    expect(empty.toJSON()).toBeNull();

    const unknown = render(
      <DiscographySections
        albums={[release('X', 'bootleg'), release('Y', '')]}
        onAlbumPress={jest.fn()}
      />,
    );
    expect(unknown.toJSON()).toBeNull();
  });

  it('shows no chip bar when only one record type is present, just its rail', () => {
    render(
      <DiscographySections
        albums={[release('S1', 'single'), release('S2', 'single')]}
        onAlbumPress={jest.fn()}
      />,
    );

    expect(screen.queryAllByTestId(DISCOGRAPHY_CHIP_TEST_ID)).toHaveLength(0);
    expect(screen.getByTestId('detail-single-0').props.accessibilityLabel).toBe(
      'Singles: S1, 1 tracks',
    );
  });

  it('shows albums, singles, EPs in that order whatever the input order, each announcing its count', () => {
    render(
      <DiscographySections
        albums={[
          release('E', 'ep'),
          release('S', 'single'),
          release('A1', 'album'),
          release('A2', 'album'),
        ]}
        onAlbumPress={jest.fn()}
      />,
    );

    const chips = screen.getAllByTestId(DISCOGRAPHY_CHIP_TEST_ID);
    expect(chips.map((chip) => propOf(chip, 'testID'))).toEqual([
      'detail-discography-album',
      'detail-discography-single',
      'detail-discography-ep',
    ]);
    expect(chips.map((chip) => propOf(chip, 'accessibilityLabel'))).toEqual([
      'Albums, 2',
      'Singles, 1',
      'EPs, 1',
    ]);
    expect(screen.getByTestId('detail-discography-album').props.accessibilityState).toEqual({
      selected: true,
    });
  });
});

describe('DiscographySections(): choosing a chip', () => {
  it('marks only the pressed chip selected and shows only its releases', () => {
    render(
      <DiscographySections
        albums={[release('A1', 'album'), release('E1', 'ep')]}
        onAlbumPress={jest.fn()}
      />,
    );

    fireEvent.press(screen.getByTestId('detail-discography-ep'));

    expect(screen.getByTestId('detail-discography-ep').props.accessibilityState).toEqual({
      selected: true,
    });
    expect(screen.getByTestId('detail-discography-album').props.accessibilityState).toEqual({
      selected: false,
    });
    expect(screen.getByTestId('detail-ep-0').props.accessibilityLabel).toBe('EPs: E1, 1 tracks');
    expect(screen.queryByText('A1')).toBeNull();
  });

  it('falls back to the first present type when the chosen type leaves the discography', () => {
    const { rerender } = render(
      <DiscographySections
        albums={[release('A1', 'album'), release('S1', 'single')]}
        onAlbumPress={jest.fn()}
      />,
    );
    fireEvent.press(screen.getByTestId('detail-discography-single'));

    rerender(
      <DiscographySections
        albums={[release('A1', 'album'), release('E1', 'ep')]}
        onAlbumPress={jest.fn()}
      />,
    );

    expect(screen.getByTestId('detail-discography-album').props.accessibilityState).toEqual({
      selected: true,
    });
    expect(screen.getByTestId('detail-discography-ep').props.accessibilityState).toEqual({
      selected: false,
    });
    expect(screen.getByTestId('detail-album-0').props.accessibilityLabel).toBe(
      'Albums: A1, 1 tracks',
    );
  });
});

describe('DiscographySections(): pressing a release', () => {
  it('hands the caller the pressed album, once', () => {
    const albums = [release('A1', 'album'), release('A2', 'album')];
    const onAlbumPress = jest.fn();
    render(<DiscographySections albums={albums} onAlbumPress={onAlbumPress} />);

    fireEvent.press(screen.getByTestId('detail-album-1'));

    expect(onAlbumPress).toHaveBeenCalledTimes(1);
    expect(onAlbumPress).toHaveBeenCalledWith(albums[1]);
  });

  it('hands the caller the pressed release from the filtered rail, not the unfiltered list', () => {
    const albums = [release('A1', 'album'), release('S1', 'single'), release('S2', 'single')];
    const onAlbumPress = jest.fn();
    render(<DiscographySections albums={albums} onAlbumPress={onAlbumPress} />);

    fireEvent.press(screen.getByTestId('detail-discography-single'));
    fireEvent.press(screen.getByTestId('detail-single-1'));

    expect(onAlbumPress).toHaveBeenCalledTimes(1);
    expect(onAlbumPress).toHaveBeenCalledWith(albums[2]);
  });
});

describe('DiscographySections(): the 10-release cap and "See all"', () => {
  it('offers "See all" at 11 releases of a type but not at exactly 10', () => {
    const { rerender } = render(
      <DiscographySections albums={releases(RELEASE_CAP, 'album', 'A')} onAlbumPress={jest.fn()} />,
    );
    expect(screen.queryByTestId('detail-see-all-album')).toBeNull();

    rerender(
      <DiscographySections
        albums={releases(RELEASE_CAP + 1, 'album', 'A')}
        onAlbumPress={jest.fn()}
      />,
    );
    expect(screen.getByTestId('detail-see-all-album')).toBeTruthy();
  });

  it('collapses back to the cap after switching to another chip and returning', () => {
    render(
      <DiscographySections
        albums={[
          ...releases(OVER_CAP_RELEASES, 'album', 'A'),
          ...releases(OVER_CAP_RELEASES, 'single', 'S'),
        ]}
        onAlbumPress={jest.fn()}
      />,
    );

    fireEvent.press(screen.getByTestId('detail-see-all-album'));
    expect(screen.queryByTestId('detail-see-all-album')).toBeNull();

    fireEvent.press(screen.getByTestId('detail-discography-single'));
    expect(screen.getByTestId('detail-see-all-single')).toBeTruthy();

    fireEvent.press(screen.getByTestId('detail-discography-album'));
    expect(screen.getByTestId('detail-see-all-album')).toBeTruthy();
  });

  it('collapses back to the cap when the already-selected chip is pressed again', () => {
    render(
      <DiscographySections
        albums={[...releases(OVER_CAP_RELEASES, 'album', 'A'), release('S', 'single')]}
        onAlbumPress={jest.fn()}
      />,
    );

    fireEvent.press(screen.getByTestId('detail-see-all-album'));
    fireEvent.press(screen.getByTestId('detail-discography-album'));

    expect(screen.getByTestId('detail-see-all-album')).toBeTruthy();
  });
});

describe('DiscographySections(): "See all" announces the true total, not the capped window', () => {
  it('says the full count of releases behind the cap, not the 10 shown', () => {
    render(
      <DiscographySections
        albums={releases(ALBUMS_TOTAL, 'album', 'A')}
        onAlbumPress={jest.fn()}
      />,
    );

    const label = propOf(screen.getByTestId('detail-see-all-album'), 'accessibilityLabel');
    expect(label).toBe('See all 15 albums');
  });
});

function measureDiscographyGrid(width: number) {
  fireEvent(screen.getByTestId('detail-discography-grid-measure'), 'layout', {
    nativeEvent: { layout: { width, height: 400, x: 0, y: 0 } },
  });
}

function renderedWidth(testID: string): number {
  const { width } = styleOf(screen.getByTestId(testID));
  if (typeof width !== 'number') throw new Error(`${testID} has no numeric width`);
  return width;
}

describe('DiscographySections(): on native at 1440px nothing changes', () => {
  afterEach(() => {
    setPlatformOS('ios');
    setWindowWidth(WINDOW_WIDTH.phone);
  });

  it('keeps the Android rail with 128px cards at a 1440px window', () => {
    setPlatformOS('android');
    setWindowWidth(WINDOW_WIDTH.desktop);
    render(
      <DiscographySections
        albums={releases(FEW_RELEASES, 'album', 'A')}
        onAlbumPress={jest.fn()}
      />,
    );

    expect(screen.getByTestId('detail-discography-rail')).toBeTruthy();
    expect(screen.queryByTestId('detail-discography-grid')).toBeNull();
    expect(renderedWidth('detail-album-0')).toBe(RAIL_CARD_WIDTH);
  });
});

describe('DiscographySections(): the grid on the web at 1440px', () => {
  beforeEach(() => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.desktop);
  });

  afterEach(() => {
    setPlatformOS('ios');
    setWindowWidth(WINDOW_WIDTH.phone);
  });

  it('shows every card at a positive width before the grid has been measured', () => {
    render(
      <DiscographySections
        albums={releases(THREE_RELEASES, 'album', 'A')}
        onAlbumPress={jest.fn()}
      />,
    );

    expect(screen.getAllByTestId(ALBUM_CARD_TEST_ID)).toHaveLength(THREE_RELEASES);
    expect(renderedWidth('detail-album-0')).toEqual(expect.any(Number));
    expect(renderedWidth('detail-album-0')).toBeGreaterThan(0);
  });

  it('sizes cards so 4 to 6 fit the measured width, and resizes them when it changes', () => {
    render(
      <DiscographySections
        albums={releases(GRID_RELEASES, 'album', 'A')}
        onAlbumPress={jest.fn()}
      />,
    );

    measureDiscographyGrid(NARROW_GRID_WIDTH);
    const at640 = renderedWidth('detail-album-0');
    expect(at640 * MIN_COLUMNS).toBeLessThanOrEqual(NARROW_GRID_WIDTH);
    expect(at640 * TOO_MANY_COLUMNS).toBeGreaterThan(NARROW_GRID_WIDTH);

    measureDiscographyGrid(WIDE_GRID_WIDTH);
    const at1200 = renderedWidth('detail-album-0');
    expect(at1200 * MIN_COLUMNS).toBeLessThanOrEqual(WIDE_GRID_WIDTH);
    expect(at1200 * TOO_MANY_COLUMNS).toBeGreaterThan(WIDE_GRID_WIDTH);
    expect(at1200).toBeGreaterThan(at640);
  });

  it('keeps the card width when only the window changes and the measured width does not', () => {
    const albums = releases(GRID_RELEASES, 'album', 'A');
    const { rerender } = render(<DiscographySections albums={albums} onAlbumPress={jest.fn()} />);
    measureDiscographyGrid(MEASURED_GRID_WIDTH);
    const before = renderedWidth('detail-album-0');

    setWindowWidth(WINDOW_WIDTH.fullHd);
    rerender(<DiscographySections albums={albums} onAlbumPress={jest.fn()} />);

    expect(renderedWidth('detail-album-0')).toBe(before);
  });

  it('never gives a card a negative width when the grid measures zero or very narrow', () => {
    render(
      <DiscographySections
        albums={releases(GRID_RELEASES, 'album', 'A')}
        onAlbumPress={jest.fn()}
      />,
    );

    measureDiscographyGrid(0);
    expect(renderedWidth('detail-album-0')).toBeGreaterThanOrEqual(0);

    measureDiscographyGrid(TINY_GRID_WIDTH);
    const narrow = renderedWidth('detail-album-0');
    expect(narrow).toBeGreaterThanOrEqual(0);
    expect(narrow * MIN_COLUMNS).toBeLessThanOrEqual(TINY_GRID_WIDTH);
  });

  it('caps the grid at 10 with "See all 15 albums", then shows all 15 when pressed', () => {
    render(
      <DiscographySections
        albums={releases(ALBUMS_TOTAL, 'album', 'A')}
        onAlbumPress={jest.fn()}
      />,
    );
    measureDiscographyGrid(MEASURED_GRID_WIDTH);

    expect(screen.getByTestId('detail-see-all-album').props.accessibilityLabel).toBe(
      'See all 15 albums',
    );
    expect(screen.getByTestId('detail-album-9')).toBeTruthy();
    expect(screen.queryByTestId('detail-album-10')).toBeNull();

    fireEvent.press(screen.getByTestId('detail-see-all-album'));

    expect(screen.queryByTestId('detail-see-all-album')).toBeNull();
    expect(screen.getByTestId('detail-album-14')).toBeTruthy();
  });

  it('offers no "See all" in the grid at exactly 10 releases', () => {
    render(
      <DiscographySections albums={releases(RELEASE_CAP, 'album', 'A')} onAlbumPress={jest.fn()} />,
    );
    measureDiscographyGrid(MEASURED_GRID_WIDTH);

    expect(screen.queryByTestId('detail-see-all-album')).toBeNull();
    expect(screen.getByTestId('detail-album-9')).toBeTruthy();
  });

  it('announces the singles total on "See all" after switching chips in the grid', () => {
    render(
      <DiscographySections
        albums={[
          ...releases(OVER_CAP_RELEASES, 'album', 'A'),
          ...releases(SINGLES_TOTAL, 'single', 'S'),
        ]}
        onAlbumPress={jest.fn()}
      />,
    );
    measureDiscographyGrid(MEASURED_GRID_WIDTH);

    fireEvent.press(screen.getByTestId('detail-discography-single'));

    expect(screen.getByTestId('detail-see-all-single').props.accessibilityLabel).toBe(
      'See all 13 singles',
    );
  });

  it('swaps the grid to the chosen chip and opens the pressed release from it', () => {
    const albums = [release('A1', 'album'), release('A2', 'album'), release('E1', 'ep')];
    const onAlbumPress = jest.fn();
    render(<DiscographySections albums={albums} onAlbumPress={onAlbumPress} />);
    measureDiscographyGrid(MEASURED_GRID_WIDTH);

    fireEvent.press(screen.getByTestId('detail-discography-ep'));

    expect(screen.getByTestId('detail-discography-grid')).toBeTruthy();
    expect(screen.getByTestId('detail-ep-0').props.accessibilityLabel).toBe('EPs: E1, 1 tracks');
    expect(screen.queryByTestId('detail-album-0')).toBeNull();
    expect(screen.queryByTestId('detail-ep-1')).toBeNull();

    fireEvent.press(screen.getByTestId('detail-ep-0'));
    expect(onAlbumPress).toHaveBeenCalledTimes(1);
    expect(onAlbumPress).toHaveBeenCalledWith(albums[2]);
  });

  it('opens the pressed grid card, once', () => {
    const albums = releases(PRESSABLE_RELEASES, 'album', 'A');
    const onAlbumPress = jest.fn();
    render(<DiscographySections albums={albums} onAlbumPress={onAlbumPress} />);
    measureDiscographyGrid(MEASURED_GRID_WIDTH);

    fireEvent.press(screen.getByTestId('detail-album-5'));

    expect(onAlbumPress).toHaveBeenCalledTimes(1);
    expect(onAlbumPress).toHaveBeenCalledWith(albums[5]);
  });

  it('exposes each grid card to assistive tech as a named button', () => {
    render(<DiscographySections albums={[release('A1', 'album')]} onAlbumPress={jest.fn()} />);
    measureDiscographyGrid(MEASURED_GRID_WIDTH);

    expect(screen.getByRole('button', { name: 'Albums: A1, 1 tracks' })).toBe(
      screen.getByTestId('detail-album-0'),
    );
  });

  it('renders nothing for an empty discography', () => {
    const empty = render(<DiscographySections albums={[]} onAlbumPress={jest.fn()} />);

    expect(empty.toJSON()).toBeNull();
  });
});
