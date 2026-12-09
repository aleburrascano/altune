import { Text } from 'react-native';
import { flatStyle, propOf } from '@testing/nodeProps';
import { render, screen } from '@testing-library/react-native';
import type { ReactTestRendererJSON } from 'react-test-renderer';
import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import { AlbumCardsSkeleton } from '@features/search/view/DetailSkeleton';
import { DetailScaffold } from '@features/search/view/DetailScaffold';
import { DiscographySections } from '@features/search/view/DiscographySections';
import { RelatedTracksSection } from '@features/search/view/RelatedTracksSection';
import { cardColumnsFor, gridCellWidthFor } from '@features/search/view/detailStyles';
import { createTestQueryClient, createWrapper, signInTestUser } from '@testing/queryHarness';
import {
  navigatorWrapper,
  recordingNavigator,
} from '@features/search/__tests__/recordingNavigator';

const { __http } = require('@testing/doubles/fetch.js');

const GUTTER = 16;
const ALBUM_CARD_SIZE = 128;
const SKELETON_CARD_WIDTH = 130;
const RELATED_CARD_WIDTH = 132;
const MANY_ALBUMS = 12;
const NARROW_WIDTH = 20;
const NARROWER_WIDTH = 35;
const COLUMNS = 4;

function relatedTrack(title: string): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'track',
    title,
    subtitle: null,
    image_url: null,
    confidence: 'high',
    sources: [{ provider: 'test', external_id: title, url: `https://altune.test/${title}` }],
    extras: {},
  });
}

function album(
  title: string,
  extras: Record<string, unknown> = { record_type: 'album' },
): DiscoveryResult {
  return discoveryResultFactory.build({
    kind: 'album',
    title,
    subtitle: null,
    image_url: null,
    confidence: 'high',
    sources: [{ provider: 'test', external_id: title, url: `https://altune.test/${title}` }],
    extras,
  });
}

function styleOf(testID: string): Record<string, unknown> {
  return flatStyle(propOf(screen.getByTestId(testID), 'style'));
}

function widthsInSubtree(node: ReactTestRendererJSON): number[] {
  const width = flatStyle(node.props.style).width;
  const widths: number[] = [];
  if (typeof width === 'number') widths.push(width);
  node.children?.forEach((child) => {
    if (typeof child === 'object' && child !== null) widths.push(...widthsInSubtree(child));
  });
  return widths;
}

function findByTestId(
  node: ReactTestRendererJSON | ReactTestRendererJSON[] | null,
  testID: string,
): ReactTestRendererJSON | null {
  if (node == null) {
    return null;
  }
  if (Array.isArray(node)) {
    for (const child of node) {
      const found = findByTestId(child, testID);
      if (found != null) {
        return found;
      }
    }
    return null;
  }
  if (node.props?.testID === testID) {
    return node;
  }
  if (node.children == null) {
    return null;
  }
  const children = node.children.filter(
    (child): child is ReactTestRendererJSON => typeof child === 'object' && child !== null,
  );
  for (const child of children) {
    const found = findByTestId(child, testID);
    if (found != null) {
      return found;
    }
  }
  return null;
}

describe('detail layout: current rendered widths and margins stay pinned', () => {
  it('keeps the scaffold body gutter at 16px', () => {
    render(
      <DetailScaffold title="A Title" artworkUrl={null} onBack={jest.fn()} actions={null}>
        <Text>content</Text>
      </DetailScaffold>,
    );

    expect(styleOf('detail-body').paddingHorizontal).toBe(GUTTER);
  });

  it('keeps the discography rail bleeding edge-to-edge by the gutter, with its content padded back in', () => {
    render(<DiscographySections albums={[album('Album One')]} onAlbumPress={jest.fn()} />);

    const rail = styleOf('detail-discography-rail');
    expect(rail.marginHorizontal).toBe(-GUTTER);
  });

  it('keeps discography cards at 128px wide', () => {
    render(<DiscographySections albums={[album('Album One')]} onAlbumPress={jest.fn()} />);

    expect(styleOf('detail-album-0').width).toBe(ALBUM_CARD_SIZE);
  });

  it('keeps the discography see-all card at 128 by 128', () => {
    const albums = Array.from({ length: MANY_ALBUMS }, (_unused, i) => album(`Album ${i}`));
    render(<DiscographySections albums={albums} onAlbumPress={jest.fn()} />);

    const seeAll = styleOf('detail-see-all-album');
    expect(seeAll.width).toBe(ALBUM_CARD_SIZE);
    expect(seeAll.height).toBe(ALBUM_CARD_SIZE);
  });

  it('keeps the discography skeleton cards at 130px', () => {
    render(<AlbumCardsSkeleton />);

    const skeletonRail = findByTestId(screen.toJSON(), 'detail-discography-skeleton');
    expect(widthsInSubtree(skeletonRail!)).toContain(SKELETON_CARD_WIDTH);
  });

  it('keeps related-tracks cards at 132px wide', async () => {
    await signInTestUser();
    __http.reply('GET /v1/discovery/tracks/soundcloud/sc-1/related', {
      status: 200,
      json: {
        items: [relatedTrack('Track A'), relatedTrack('Track B')],
        provider_name: 'soundcloud',
        status: 'ok',
      },
    });
    const seed: DiscoveryResult = {
      ...album('Seed Album'),
      sources: [{ provider: 'soundcloud', external_id: 'sc-1', url: 'https://sc/sc-1' }],
    };
    render(<RelatedTracksSection picked={seed} detailRoute="/discover/detail" />, {
      wrapper: navigatorWrapper(recordingNavigator(), createWrapper(createTestQueryClient())),
    });

    await screen.findByTestId('detail-related-0');
    expect(styleOf('detail-related-0').width).toBe(RELATED_CARD_WIDTH);
  });
});

describe('gridCellWidthFor(): never returns a negative or zero card width', () => {
  it('clamps to a positive width when the measured container is too narrow for its columns', () => {
    expect(gridCellWidthFor(NARROW_WIDTH, COLUMNS)).toBeGreaterThan(0);
    expect(gridCellWidthFor(0, COLUMNS)).toBeGreaterThan(0);
    expect(gridCellWidthFor(NARROWER_WIDTH, COLUMNS)).toBeGreaterThan(0);
  });
});

describe('cardColumnsFor(): whole cards that fit with a gap between them', () => {
  const CARD = 132;
  const TWO_CARDS_AND_GAP = 276;
  const TWO_COLUMNS = 2;

  it('gives two columns when two cards and the gap fit exactly', () => {
    expect(cardColumnsFor(TWO_CARDS_AND_GAP, CARD)).toBe(TWO_COLUMNS);
  });

  it('gives one column when the width is a pixel short of two', () => {
    expect(cardColumnsFor(TWO_CARDS_AND_GAP - 1, CARD)).toBe(1);
  });

  it('never gives fewer than one column, even with no width', () => {
    expect(cardColumnsFor(0, CARD)).toBe(1);
  });
});
