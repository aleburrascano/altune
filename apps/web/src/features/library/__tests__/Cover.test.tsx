import { Cover } from '@features/library/view/Cover';
import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';

const URLS = [
  'https://img.example/1.jpg',
  'https://img.example/2.jpg',
  'https://img.example/3.jpg',
  'https://img.example/4.jpg',
  'https://img.example/5.jpg',
];

const TILES = 4;
const FEW = 2;

describe('Cover', () => {
  it('tiles the first four images of a playlist', () => {
    const { container } = render(
      <Cover imageUrls={URLS} label="Morning" shape="square" icon="playlist" size="cover" />,
    );

    expect(container.querySelector('.mosaic')).not.toBeNull();
    expect(Array.from(container.querySelectorAll('img')).map((img) => img.src)).toEqual(
      URLS.slice(0, TILES),
    );
  });

  it('shows one image alone when there are fewer than four', () => {
    const { container } = render(
      <Cover
        imageUrls={URLS.slice(0, FEW)}
        label="Morning"
        shape="square"
        icon="playlist"
        size="fill"
      />,
    );

    expect(container.querySelector('.mosaic')).toBeNull();
    expect(container.querySelectorAll('img')).toHaveLength(1);
  });

  it('sets the name as a sleeve when there is no image', () => {
    const { container } = render(
      <Cover imageUrls={[]} label="Morning" shape="square" icon="playlist" size="fill" />,
    );

    expect(container.querySelector('.sleeve')).toHaveTextContent('Morning');
  });
});
