import { fireEvent, render, screen } from '@testing-library/react-native';
import { styleOf } from '@testing/nodeProps';
import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import { darkTheme } from '@shared/ui';

import { AlbumRail } from '@features/search/__tests__/albumViews';
import { setPlatformOS } from '@testing/setPlatformOS';
import { WINDOW_WIDTH, setWindowWidth } from '@testing/setWindowWidth';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';

beforeEach(() => {
  recordLogs();
});

beforeEach(() => {
  setWindowWidth(WINDOW_WIDTH.phone);
});

afterEach(() => {
  setPlatformOS('ios');
  setWindowWidth(WINDOW_WIDTH.phone);
});

function album(title: string): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'album',
    title,
    subtitle: null,
    image_url: null,
    confidence: 'high',
    sources: [{ provider: 'test', external_id: title, url: `https://altune.test/${title}` }],
    extras: { record_type: 'album' },
  });
}

function renderRail(items: DiscoveryResult[] = [album('A1'), album('A2')]) {
  render(
    <AlbumRail
      items={items}
      total={items.length}
      hasMore={false}
      typeKey="album"
      typeLabel="Albums"
      onAlbumPress={jest.fn()}
      onSeeAll={jest.fn()}
    />,
  );
}

const ALBUM_CARD_TEST_ID = /^detail-album-\d+$/;
const COMPACT_CARD_WIDTH = 128;

describe('AlbumRail: compact (native, or web at a narrow width)', () => {
  it('renders the horizontal rail off the web platform even at a wide window width', () => {
    setWindowWidth(WINDOW_WIDTH.desktop);
    renderRail();

    expect(screen.getByTestId('detail-discography-rail')).toBeTruthy();
    expect(screen.queryByTestId('detail-discography-grid')).toBeNull();
  });

  it('carries no border on a native rail card', () => {
    setWindowWidth(WINDOW_WIDTH.desktop);
    renderRail();

    const flattened = styleOf(screen.getByTestId('detail-album-0'));

    expect(flattened.borderWidth).toBeUndefined();
  });

  it('renders the horizontal rail on the web at a narrow width', () => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.smallPhone);
    renderRail();

    expect(screen.getByTestId('detail-discography-rail')).toBeTruthy();
    expect(screen.queryByTestId('detail-discography-grid')).toBeNull();
  });
});

describe('AlbumRail: grid on the web at a wide width', () => {
  beforeEach(() => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.desktop);
  });

  it('sizes its columns from its own measured width, not the window width', () => {
    renderRail();

    const measure = screen.getByTestId('detail-discography-grid-measure');
    fireEvent(measure, 'layout', {
      nativeEvent: { layout: { width: 640, height: 400, x: 0, y: 0 } },
    });

    expect(screen.getByTestId('detail-album-0')).toHaveStyle({ width: 151 });
    expect(screen.getByTestId('detail-album-1')).toHaveStyle({ width: 151 });
  });

  it('picks up more columns when its measured width is wider than the window', () => {
    setWindowWidth(WINDOW_WIDTH.laptop);
    renderRail();

    const measure = screen.getByTestId('detail-discography-grid-measure');
    fireEvent(measure, 'layout', {
      nativeEvent: { layout: { width: 1152, height: 400, x: 0, y: 0 } },
    });

    expect(screen.getByTestId('detail-album-0')).toHaveStyle({ width: 182 });
    expect(screen.getByTestId('detail-album-1')).toHaveStyle({ width: 182 });
  });

  it('draws a transparent ring on a resting grid card', () => {
    renderRail();

    expect(screen.getByTestId('detail-album-0')).toHaveStyle({
      borderWidth: 2,
      borderColor: 'transparent',
    });
  });

  it('fills a grid card with the raised surface while hovered, and clears it on hover-out', () => {
    renderRail();
    const card = screen.getByTestId('detail-album-0');

    fireEvent(card, 'hoverIn');
    expect(card).toHaveStyle({ backgroundColor: darkTheme.color.surface2 });
    expect(card).toHaveStyle({ borderColor: 'transparent' });

    fireEvent(card, 'hoverOut');
    expect(card).not.toHaveStyle({ backgroundColor: darkTheme.color.surface2 });
  });

  it('rings a focused grid card in the accent colour, and clears it on blur', () => {
    renderRail();
    const card = screen.getByTestId('detail-album-0');

    fireEvent(card, 'focus');
    expect(card).toHaveStyle({ borderWidth: 2, borderColor: darkTheme.color.accent });
    expect(card).not.toHaveStyle({ backgroundColor: darkTheme.color.surface2 });
    expect(screen.getByTestId('detail-album-1')).toHaveStyle({ borderColor: 'transparent' });

    fireEvent(card, 'blur');
    expect(card).toHaveStyle({ borderColor: 'transparent' });
  });
});

describe('AlbumRail: crossing the wide breakpoint on the web', () => {
  beforeEach(() => {
    setPlatformOS('web');
  });

  afterEach(() => {
    setPlatformOS('ios');
  });

  it('is a rail at 999px and becomes a grid at 1000px', () => {
    setWindowWidth(WINDOW_WIDTH.justUnderWideWeb);
    const props = {
      items: [album('A1'), album('A2')],
      total: 2,
      hasMore: false,
      typeKey: 'album',
      typeLabel: 'Albums',
      onAlbumPress: jest.fn(),
      onSeeAll: jest.fn(),
    };
    const { rerender } = render(<AlbumRail {...props} />);
    expect(screen.getByTestId('detail-discography-rail')).toBeTruthy();
    expect(screen.queryByTestId('detail-discography-grid')).toBeNull();

    setWindowWidth(WINDOW_WIDTH.wideWeb);
    rerender(<AlbumRail {...props} />);
    expect(screen.queryByTestId('detail-discography-rail')).toBeNull();
    expect(screen.getByTestId('detail-discography-grid')).toBeTruthy();
  });
});

describe('AlbumRail: grid edges on the web at a wide width', () => {
  beforeEach(() => {
    setPlatformOS('web');
    setWindowWidth(WINDOW_WIDTH.desktop);
  });

  afterEach(() => {
    setPlatformOS('ios');
  });

  it('renders no card and no "See all" when it has no items', () => {
    render(
      <AlbumRail
        items={[]}
        total={0}
        hasMore={false}
        typeKey="album"
        typeLabel="Albums"
        onAlbumPress={jest.fn()}
        onSeeAll={jest.fn()}
      />,
    );

    expect(screen.queryAllByTestId(ALBUM_CARD_TEST_ID)).toHaveLength(0);
    expect(screen.queryByTestId('detail-see-all-album')).toBeNull();
  });

  it('announces the full total on the grid "See all" card and asks for more once when pressed', () => {
    const onSeeAll = jest.fn();
    const items = Array.from({ length: 10 }, (_unused, i) => album(`A${i}`));
    render(
      <AlbumRail
        items={items}
        total={25}
        hasMore
        typeKey="album"
        typeLabel="Albums"
        onAlbumPress={jest.fn()}
        onSeeAll={onSeeAll}
      />,
    );
    fireEvent(screen.getByTestId('detail-discography-grid-measure'), 'layout', {
      nativeEvent: { layout: { width: 800, height: 400, x: 0, y: 0 } },
    });

    const seeAll = screen.getByTestId('detail-see-all-album');
    expect(seeAll.props.accessibilityLabel).toBe('See all 25 albums');
    fireEvent.press(seeAll);
    expect(onSeeAll).toHaveBeenCalledTimes(1);
  });

  it('sizes the "See all" tile from the grid\'s computed card width, not a fixed size', () => {
    const items = Array.from({ length: 10 }, (_unused, i) => album(`A${i}`));
    render(
      <AlbumRail
        items={items}
        total={25}
        hasMore
        typeKey="album"
        typeLabel="Albums"
        onAlbumPress={jest.fn()}
        onSeeAll={jest.fn()}
      />,
    );
    fireEvent(screen.getByTestId('detail-discography-grid-measure'), 'layout', {
      nativeEvent: { layout: { width: 800, height: 400, x: 0, y: 0 } },
    });

    const cardStyle = styleOf(screen.getByTestId('detail-album-0'));
    const cardWidth = cardStyle.width;
    const seeAllStyle = styleOf(screen.getByTestId('detail-see-all-album'));
    const seeAllWidth = seeAllStyle.width;

    expect(seeAllWidth).toBe(cardWidth);
    expect(seeAllWidth).not.toBe(COMPACT_CARD_WIDTH);
  });
});
