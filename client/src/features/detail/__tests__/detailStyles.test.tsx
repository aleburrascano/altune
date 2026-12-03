import { Text } from 'react-native';
import { flatStyle, propOf } from '@testing/nodeProps';
import { render, screen } from '@testing-library/react-native';
import type { ReactTestRendererJSON } from 'react-test-renderer';
import type { DiscoveryResult } from '@shared/catalog';
import { discoveryResultFactory } from '@testing/factories';
import { AlbumCardsSkeleton } from '@features/detail/view/DetailSkeleton';
import { DetailScaffold } from '@features/detail/view/DetailScaffold';
import { DiscographySections } from '@features/detail/view/DiscographySections';
import { RelatedTracksSection } from '@features/detail/view/RelatedTracksSection';
import { gridCellWidthFor } from '@features/detail/view/detailStyles';
import { createTestQueryClient, createWrapper, signInTestUser } from '@testing/queryHarness';
import {
  navigatorWrapper,
  recordingNavigator,
} from '@features/detail/__tests__/recordingNavigator';

const { __http } = require('@testing/doubles/fetch.js');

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
  const children = (node.children ?? []).filter(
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

    expect(styleOf('detail-body').paddingHorizontal).toBe(16);
  });

  it('keeps the discography rail bleeding edge-to-edge by the gutter, with its content padded back in', () => {
    render(<DiscographySections albums={[album('Album One')]} onAlbumPress={jest.fn()} />);

    const rail = styleOf('detail-discography-rail');
    expect(rail.marginHorizontal).toBe(-16);
  });

  it('keeps discography cards at 128px wide', () => {
    render(<DiscographySections albums={[album('Album One')]} onAlbumPress={jest.fn()} />);

    expect(styleOf('detail-album-0').width).toBe(128);
  });

  it('keeps the discography see-all card at 128 by 128', () => {
    const albums = Array.from({ length: 12 }, (_unused, i) => album(`Album ${i}`));
    render(<DiscographySections albums={albums} onAlbumPress={jest.fn()} />);

    const seeAll = styleOf('detail-see-all-album');
    expect(seeAll.width).toBe(128);
    expect(seeAll.height).toBe(128);
  });

  it('keeps the discography skeleton cards at 130px', () => {
    render(<AlbumCardsSkeleton />);

    const skeletonRail = findByTestId(screen.toJSON(), 'detail-discography-skeleton');
    expect(widthsInSubtree(skeletonRail!)).toContain(130);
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
    render(<RelatedTracksSection result={seed} detailRoute="/discover/detail" />, {
      wrapper: navigatorWrapper(recordingNavigator(), createWrapper(createTestQueryClient())),
    });

    await screen.findByTestId('detail-related-0');
    expect(styleOf('detail-related-0').width).toBe(132);
  });
});

describe('gridCellWidthFor(): never returns a negative or zero card width', () => {
  it('clamps to a positive width when the measured container is too narrow for its columns', () => {
    expect(gridCellWidthFor(20, 4)).toBeGreaterThan(0);
    expect(gridCellWidthFor(0, 4)).toBeGreaterThan(0);
    expect(gridCellWidthFor(35, 4)).toBeGreaterThan(0);
  });
});
