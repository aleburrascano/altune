import { Text } from 'react-native';

import { fireEvent, render, screen, within } from '@testing-library/react-native';

import { DetailBodyLayout } from '@features/search/view/DetailBodyLayout';
import { DetailScaffold } from '@features/search/view/DetailScaffold';
import { DiscographySections } from '@features/search/view/DiscographySections';
import { propOf } from '@testing/nodeProps';
import { discoveryResultFactory } from '@testing/factories';
import { fieldOf } from '@testing/typedDoubles';
import { setPlatformOS } from '@testing/setPlatformOS';
import { WINDOW_WIDTH, setWindowWidth } from '@testing/setWindowWidth';
import { recordLogs } from '@testing/fakes/log/inMemoryLogger';

const ALBUM_COUNT = 3;
const LONG_TITLE_REPEATS = 12;
const TITLE_MATCHES_WITH_HIDDEN = 2;

beforeEach(() => {
  recordLogs();
});

beforeEach(() => {
  setWindowWidth(WINDOW_WIDTH.phone);
});

const ANY_TEXT = /.+/;

function textsIn(testID: string): unknown[] {
  return within(screen.getByTestId(testID))
    .getAllByText(ANY_TEXT)
    .map((node) => propOf(node, 'children'));
}

function artworkUris(scope: Pick<typeof screen, 'queryAllByTestId'> = screen): string[] {
  return scope
    .queryAllByTestId('detail-artwork')
    .map((node) => fieldOf([propOf(node, 'source')].flat()[0], 'uri'))
    .filter((uri): uri is string => typeof uri === 'string');
}

describe('DetailScaffold', () => {
  function renderScaffold(overrides: Partial<Parameters<typeof DetailScaffold>[0]> = {}) {
    const onBack = jest.fn();
    const props = {
      title: 'Random Access Memories',
      artworkUrl: 'https://cdn.altune.test/rand.jpg',
      onBack,
      actions: <Text>actions-slot</Text>,
      facts: <Text>facts-slot</Text>,
      children: <Text>children-slot</Text>,
      ...overrides,
    };
    render(<DetailScaffold {...props} />);
    return { onBack };
  }

  describe('DetailScaffold', () => {
    it('renders the title in the banner', () => {
      renderScaffold();
      expect(screen.getByTestId('detail-banner-title')).toHaveTextContent('Random Access Memories');
    });

    it('renders the secondary node under the banner title', () => {
      renderScaffold({ secondary: <Text>2013</Text> });
      expect(screen.getByText('2013')).toBeTruthy();
    });

    it('calls onBack when the back button is pressed', () => {
      const { onBack } = renderScaffold();
      fireEvent.press(screen.getByTestId('detail-back'));
      expect(onBack).toHaveBeenCalledTimes(1);
    });

    it('renders the body in actions, then facts, then children order', () => {
      renderScaffold();
      expect(textsIn('detail-body')).toEqual(['actions-slot', 'facts-slot', 'children-slot']);
    });

    it('has no menu button and no detail-menu testID when menuItems is absent', () => {
      renderScaffold();
      expect(screen.queryByTestId('detail-menu')).toBeNull();
    });

    it('opens the context menu on menu press and closes it on backdrop press', () => {
      const onPress = jest.fn();
      renderScaffold({ menuItems: [{ label: 'Share', onPress }] });

      expect(screen.queryByLabelText('Share')).toBeNull();

      fireEvent.press(screen.getByTestId('detail-menu'));
      expect(screen.getByLabelText('Share')).toBeTruthy();

      fireEvent.press(screen.getByLabelText('Close menu'));
      expect(screen.queryByLabelText('Share')).toBeNull();
    });

    it('runs the pressed menu item and closes the menu', () => {
      const onPress = jest.fn();
      renderScaffold({ menuItems: [{ label: 'Share', onPress }] });

      fireEvent.press(screen.getByTestId('detail-menu'));
      fireEvent.press(screen.getByLabelText('Share'));

      expect(onPress).toHaveBeenCalledTimes(1);
      expect(screen.queryByLabelText('Share')).toBeNull();
    });
  });

  describe('DetailScaffold keeps its behaviour through the split', () => {
    it('shows the artwork in the hero when there is one', () => {
      renderScaffold({ artworkUrl: 'https://cdn.altune.test/rand.jpg' });
      expect(artworkUris()).toEqual(['https://cdn.altune.test/rand.jpg']);
    });

    it('still renders the banner title and the body when there is no artwork', () => {
      renderScaffold({ artworkUrl: null });
      expect(artworkUris()).toEqual([]);
      expect(screen.getByTestId('detail-banner-title')).toHaveTextContent('Random Access Memories');
      expect(screen.getByText('children-slot')).toBeTruthy();
    });

    it('keeps a very long title whole in the banner', () => {
      const longTitle = `${'Harder Better Faster Stronger '.repeat(LONG_TITLE_REPEATS)}(Extended Remix)`;
      renderScaffold({ title: longTitle });
      expect(screen.getByTestId('detail-banner-title')).toHaveTextContent(longTitle);
    });

    it('keeps the top bar title hidden until the page scrolls', () => {
      renderScaffold();
      expect(screen.getAllByText('Random Access Memories')).toHaveLength(1);
      expect(
        screen.getAllByText('Random Access Memories', { includeHiddenElements: true }),
      ).toHaveLength(TITLE_MATCHES_WITH_HIDDEN);
    });

    it('renders actions then children when there are no facts', () => {
      renderScaffold({ facts: undefined });
      expect(textsIn('detail-body')).toEqual(['actions-slot', 'children-slot']);
    });

    it('has no menu button when menuItems is empty', () => {
      renderScaffold({ menuItems: [] });
      expect(screen.queryByTestId('detail-menu')).toBeNull();
    });

    it('reopens the menu after it was closed', () => {
      renderScaffold({ menuItems: [{ label: 'Share', onPress: jest.fn() }] });

      fireEvent.press(screen.getByTestId('detail-menu'));
      fireEvent.press(screen.getByLabelText('Close menu'));
      fireEvent.press(screen.getByTestId('detail-menu'));

      expect(screen.getByLabelText('Share')).toBeTruthy();
    });

    it('opening and closing the menu never navigates back', () => {
      const { onBack } = renderScaffold({ menuItems: [{ label: 'Share', onPress: jest.fn() }] });

      fireEvent.press(screen.getByTestId('detail-menu'));
      fireEvent.press(screen.getByLabelText('Close menu'));

      expect(onBack).not.toHaveBeenCalled();
    });

    it('labels the back and menu buttons for screen readers', () => {
      renderScaffold({ menuItems: [{ label: 'Share', onPress: jest.fn() }] });
      expect(screen.getByRole('button', { name: 'Go back' })).toBe(
        screen.getByTestId('detail-back'),
      );
      expect(screen.getByRole('button', { name: 'More options' })).toBe(
        screen.getByTestId('detail-menu'),
      );
    });
  });

  describe('DetailScaffold on the web at a wide width', () => {
    beforeEach(() => {
      setPlatformOS('web');
      setWindowWidth(WINDOW_WIDTH.desktop);
    });

    afterEach(() => {
      setPlatformOS('ios');
      setWindowWidth(WINDOW_WIDTH.phone);
    });

    it('moves the hero banner into the left column beside the actions', () => {
      renderScaffold();

      expect(screen.queryByTestId('detail-body')).toBeNull();
      expect(textsIn('detail-body-left')).toEqual(['Random Access Memories', 'actions-slot']);
      expect(screen.getByTestId('detail-banner-title')).toBeTruthy();
    });

    it('keeps facts and children in the right column', () => {
      renderScaffold();

      expect(textsIn('detail-body-right')).toEqual(['facts-slot', 'children-slot']);
    });
  });

  describe('DetailScaffold stays a single column on native even at a wide width', () => {
    it('keeps the compact detail-body layout when Platform.OS is not web', () => {
      setWindowWidth(WINDOW_WIDTH.desktop);
      renderScaffold();

      expect(screen.getByTestId('detail-body')).toBeTruthy();
      expect(screen.queryByTestId('detail-body-wide')).toBeNull();
    });
  });

  describe('DetailScaffold across the wide web breakpoint', () => {
    afterEach(() => {
      setPlatformOS('ios');
      setWindowWidth(WINDOW_WIDTH.phone);
    });

    it('puts the banner back above a single column when the web window narrows from 1440px to 800px', () => {
      setPlatformOS('web');
      setWindowWidth(WINDOW_WIDTH.desktop);
      const props = {
        title: 'Random Access Memories',
        artworkUrl: null,
        onBack: jest.fn(),
        actions: <Text>actions-slot</Text>,
        children: <Text>children-slot</Text>,
      };
      const { rerender } = render(<DetailScaffold {...props} />);
      expect(screen.getByTestId('detail-body-left')).toBeTruthy();

      setWindowWidth(WINDOW_WIDTH.tablet);
      rerender(<DetailScaffold {...props} />);

      expect(screen.queryByTestId('detail-body-left')).toBeNull();
      expect(screen.getByTestId('detail-body')).toBeTruthy();
      expect(screen.getByTestId('detail-banner-title')).toHaveTextContent('Random Access Memories');
      expect(screen.getByText('children-slot')).toBeTruthy();
    });

    it('stays a single column on Android at 1440px', () => {
      setPlatformOS('android');
      setWindowWidth(WINDOW_WIDTH.desktop);
      renderScaffold();

      expect(screen.getByTestId('detail-body')).toBeTruthy();
      expect(screen.queryByTestId('detail-body-left')).toBeNull();
    });
  });

  describe('DetailScaffold on the web at 1440px: what lands in each column', () => {
    beforeEach(() => {
      setPlatformOS('web');
      setWindowWidth(WINDOW_WIDTH.desktop);
    });

    afterEach(() => {
      setPlatformOS('ios');
      setWindowWidth(WINDOW_WIDTH.phone);
    });

    it('shows the artwork once, in the left column', () => {
      renderScaffold({ artworkUrl: 'https://cdn.altune.test/rand.jpg' });

      expect(artworkUris(within(screen.getByTestId('detail-body-left')))).toEqual([
        'https://cdn.altune.test/rand.jpg',
      ]);
      expect(artworkUris()).toEqual(['https://cdn.altune.test/rand.jpg']);
    });

    it('still splits into two columns with the title on the left when there is no artwork or facts', () => {
      renderScaffold({ artworkUrl: null, facts: undefined });

      expect(textsIn('detail-body-left')).toEqual(['Random Access Memories', 'actions-slot']);
      expect(textsIn('detail-body-right')).toEqual(['children-slot']);
    });

    it('keeps back and the menu working in the two-column layout', () => {
      const onPress = jest.fn();
      const { onBack } = renderScaffold({ menuItems: [{ label: 'Share', onPress }] });

      fireEvent.press(screen.getByTestId('detail-back'));
      fireEvent.press(screen.getByTestId('detail-menu'));
      fireEvent.press(screen.getByLabelText('Share'));

      expect(onBack).toHaveBeenCalledTimes(1);
      expect(onPress).toHaveBeenCalledTimes(1);
    });

    it('lays the discography out as a grid in the right column', () => {
      renderScaffold({
        children: (
          <DiscographySections
            albums={Array.from({ length: ALBUM_COUNT }, (_unused, i) =>
              discoveryResultFactory.build({
                kind: 'album',
                title: `A${i + 1}`,
                subtitle: null,
                image_url: null,
                confidence: 'high',
                sources: [],
                extras: { record_type: 'album', track_count: 1 },
              }),
            )}
            onAlbumPress={jest.fn()}
          />
        ),
      });

      const right = screen.getByTestId('detail-body-right');
      expect(within(right).getByTestId('detail-discography-grid')).toBeTruthy();
      expect(screen.queryByTestId('detail-discography-rail')).toBeNull();
    });
  });
});

describe('DetailBodyLayout', () => {
  const NARROW_WIDTH = 360;
  const WIDE_BREAKPOINT = 1000;

  beforeEach(() => {
    setWindowWidth(WINDOW_WIDTH.phone);
  });

  afterEach(() => {
    setPlatformOS('ios');
    setWindowWidth(WINDOW_WIDTH.phone);
  });

  function renderLayout(hero: React.ReactNode = <Text>hero-slot</Text>) {
    render(
      <DetailBodyLayout
        hero={hero}
        actions={<Text>actions-slot</Text>}
        facts={<Text>facts-slot</Text>}
      >
        <Text>children-slot</Text>
      </DetailBodyLayout>,
    );
  }

  describe('DetailBodyLayout: compact', () => {
    it('renders actions, facts, then children in a single column off the web platform', () => {
      setPlatformOS('ios');
      setWindowWidth(WINDOW_WIDTH.desktop);
      renderLayout();

      expect(screen.getByTestId('detail-body')).toBeTruthy();
      expect(screen.queryByTestId('detail-body-wide')).toBeNull();
    });

    it('stays a single column on the web at a narrow width', () => {
      setPlatformOS('web');
      setWindowWidth(NARROW_WIDTH);
      renderLayout();

      expect(screen.getByTestId('detail-body')).toBeTruthy();
      expect(screen.queryByTestId('detail-body-wide')).toBeNull();
    });

    it('stays a single column on the web at a wide width when there is no hero to place', () => {
      setPlatformOS('web');
      setWindowWidth(WINDOW_WIDTH.desktop);
      renderLayout(null);

      expect(screen.getByTestId('detail-body')).toBeTruthy();
      expect(screen.queryByTestId('detail-body-wide')).toBeNull();
    });
  });

  describe('DetailBodyLayout: wide web', () => {
    it('splits into a left column with the hero and actions, and a right column with facts and children', () => {
      setPlatformOS('web');
      setWindowWidth(WINDOW_WIDTH.desktop);
      renderLayout();

      expect(screen.queryByTestId('detail-body')).toBeNull();

      expect(textsIn('detail-body-left')).toEqual(['hero-slot', 'actions-slot']);
      expect(textsIn('detail-body-right')).toEqual(['facts-slot', 'children-slot']);
    });
  });

  describe('DetailBodyLayout: the wide breakpoint on the web', () => {
    beforeEach(() => {
      setPlatformOS('web');
    });

    afterEach(() => {
      setPlatformOS('ios');
    });

    it('stays a single column one pixel below the wide breakpoint', () => {
      setWindowWidth(WIDE_BREAKPOINT - 1);
      renderLayout();

      expect(screen.getByTestId('detail-body')).toBeTruthy();
      expect(screen.queryByTestId('detail-body-left')).toBeNull();
      expect(screen.queryByTestId('detail-body-right')).toBeNull();
    });

    it('splits into two columns exactly at the wide breakpoint', () => {
      setWindowWidth(WIDE_BREAKPOINT);
      renderLayout();

      expect(screen.queryByTestId('detail-body')).toBeNull();
      expect(screen.getByTestId('detail-body-left')).toBeTruthy();
      expect(screen.getByTestId('detail-body-right')).toBeTruthy();
    });

    it('keeps the left column at a fixed 360px at 1440px', () => {
      setWindowWidth(WINDOW_WIDTH.desktop);
      renderLayout();

      expect(screen.getByTestId('detail-body-left')).toHaveStyle({ width: 360 });
    });
  });
});
