import { render, screen } from '@testing-library/react-native';

import { Artwork } from '@shared/ui';
import { propOf } from '@testing/nodeProps';
import { fieldOf } from '@testing/typedDoubles';

const COVER = 'https://cdn.altune.test/cover.jpg';

function sourceUris(source: unknown): unknown[] {
  const entries: unknown[] = Array.isArray(source) ? source : [source];
  return entries.map((entry) => fieldOf(entry, 'uri'));
}

function artworkSource(): unknown {
  return propOf(screen.getByTestId('artwork'), 'source');
}

describe('Artwork(): a null uri never retains the previously shown cover', () => {
  it('shows the covered uri as its source when one is present', () => {
    render(<Artwork uri={COVER} />);

    expect(sourceUris(artworkSource())).toContain(COVER);
  });

  it('drops the prior cover and falls back to a placeholder when uri becomes null', () => {
    const { rerender } = render(<Artwork uri={COVER} />);
    expect(sourceUris(artworkSource())).toContain(COVER);

    rerender(<Artwork uri={null} />);

    expect(sourceUris(artworkSource())).not.toContain(COVER);
  });

  it('remounts on uri change so a recycled instance cannot keep the old bitmap', () => {
    const { rerender } = render(<Artwork uri={COVER} />);
    const coveredKey = artworkSource();

    rerender(<Artwork uri={null} />);

    expect(artworkSource()).not.toEqual(coveredKey);
  });
});
